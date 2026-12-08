'use strict';
const get = id => document.getElementById(id);
const number = new Intl.NumberFormat('fa-IR');
const fmt = n => number.format(n);
const ui = Object.fromEntries(['refresh','audit','consent','count','gateway','wifi-state','wifi-list','audit-state','port-list','ports-help'].map(id => [id, get(id)]));
let status = null;
let busy = false;
function el(tag, label, cls) {
  const x = document.createElement(tag);
  x.textContent = label;
  if (cls) x.className = cls;
  return x;
}
function note(where, words, error = false) {
  where.textContent = words;
  where.classList.toggle('error', error);
}
function controls() {
  ui.refresh.disabled = busy;
  ui.consent.disabled = !status?.scope || busy;
  ui.audit.disabled = !status?.scope || !ui.consent.checked || busy;
}
async function request(path, init) {
  const resp = await fetch(path, { ...init, cache: 'no-store', credentials: 'omit', redirect: 'error' });
  if (!resp.headers.get('content-type')?.startsWith('application/json')) throw new Error('ارتباط با برنامه برقرار نشد.');
  const result = await resp.json();
  if (!resp.ok) throw new Error(result.error || 'درخواست کامل نشد.');
  return result;
}
async function refresh() {
  if (busy) return;
  busy = true;
  status = null;
  ui.consent.checked = false;
  ui['port-list'].replaceChildren();
  ui['ports-help'].hidden = true;
  ui['wifi-list'].replaceChildren();
  ui.gateway.textContent = '…';
  ui.count.textContent = '…';
  note(ui['wifi-state'], 'در حال خواندن فهرست…');
  note(ui['audit-state'], 'در حال شناسایی دروازه…');
  controls();
  try {
    status = await request('/api/status');
    ui.gateway.textContent = status.gateway || '—';
    ui.count.textContent = fmt(status.networks.length);
    for (const n of status.networks) {
      const row = el('li', '');
      const label = el('div', '', 'netname');
      const name = el('bdi', n.ssid, n.active ? 'active' : '');
      const security = n.security === 'OPEN' ? 'بدون رمزنگاری' : (n.security || 'نوع امنیت نامشخص');
      label.append(name, el('small', (n.active ? 'متصل · ' : '') + security));
      row.append(label, el('span', n.signal === -1 ? 'نامشخص' : fmt(n.signal) + '٪', 'pill'));
      ui['wifi-list'].append(row);
    }
    note(ui['wifi-state'], status.notice || (status.networks.length ? '' : 'سیستم‌عامل شبکه‌ای گزارش نکرد.'), Boolean(status.notice));
    note(ui['audit-state'], status.scope ? 'آماده؛ پس از تأیید مالکیت، بررسی را شروع کن.' : 'مودم مجاز پیدا نشد؛ اتصال وای‌فای را بررسی کن.', !status.scope);
  } catch (e) {
    note(ui['wifi-state'], e.message, true);
    note(ui['audit-state'], 'بررسی در دسترس نیست.', true);
  } finally {busy = false; controls();}
}
async function audit() {
  if (busy || !status?.scope || !ui.consent.checked) return;
  busy = true;
  controls();
  note(ui['audit-state'], 'در حال بررسی پنج سرویس…');
  ui['port-list'].replaceChildren();
  ui['ports-help'].hidden = true;
  try {
    const report = await request('/api/audit', { method:'POST', headers: {'X-Khaneh-Token':status.token, 'X-Khaneh-Scope':status.scope} });
    const details = [];
    for (const p of report.ports) {
      const row = el('li','');
      const title = el('bdi', p.name + ' · ' + p.number);
      const text = p.state === 'open' ? ('باز · ' + (p.ms === 0 ? 'کمتر از ۱' : fmt(p.ms)) + ' میلی‌ثانیه') : (p.state === 'refused' ? 'اتصال رد شد' : 'پاسخی نرسید');
      row.append(title, el('span', text, 'pill' + (p.state === 'open' ? (p.number === 23 ? ' warn' : ' open') : '')));
      if (p.state === 'open' && p.number === 23) details.push('Telnet باز است؛ اگر نیازی به آن نداری در پنل مودم غیرفعالش کن.');
      ui['port-list'].append(row);
    }
    ui['ports-help'].hidden = false;
    note(ui['audit-state'], details.join(' ') || 'بررسی تمام شد. نتیجه‌ها فقط وضعیت سرویس‌های محلی را نشان می‌دهند.', details.length > 0);
  } catch(e) {note(ui['audit-state'], e.message, true);}
  finally {busy = false; ui.consent.checked = false; controls();}
}
ui.refresh.addEventListener('click', refresh);
ui.audit.addEventListener('click', audit);
ui.consent.addEventListener('change', controls);
refresh();
