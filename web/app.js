"use strict";

// The dashboard does no health math of its own: every verdict comes from
// GET /api/assessment, so the screen always matches the API and the alerts.
let assessment = null;
const el = id => document.getElementById(id);

function safe(value) { return String(value ?? "—"); }

function statusClass(status) {
  return status === "RUNNING" ? "ok" : status === "ABENDED" ? "bad" : "attention";
}

function severityClass(sev) {
  return sev === "CRITICAL" ? "bad" : sev === "WARNING" ? "attention" : "ok";
}

function duration(seconds) {
  const s = Math.max(0, Number(seconds) || 0);
  if (s < 120) return s + "s";
  if (s < 7200) return Math.round(s / 60) + "m";
  if (s < 172800) return (s / 3600).toFixed(1) + "h";
  return Math.round(s / 86400) + "d";
}

function showError(message) { el("banner").textContent = message; el("banner").className = "error"; }
function clearError() { el("banner").textContent = ""; el("banner").className = ""; }

function addCell(row, value, className) {
  const cell = document.createElement("td");
  cell.textContent = safe(value); // textContent, never innerHTML: no script injection
  if (className) cell.className = className;
  row.appendChild(cell);
  return cell;
}

function draw() {
  if (!assessment) return;
  const text = el("filter").value.trim().toLowerCase();
  const status = el("status").value;
  const health = el("health").value;
  const processes = assessment.processes.filter(p =>
    (!text || p.name.toLowerCase().includes(text)) &&
    (status === "all" || p.status.toUpperCase() === status) &&
    (health === "all" || p.severity === health));

  const body = el("rows");
  body.replaceChildren();
  for (const p of processes) {
    const row = document.createElement("tr");
    addCell(row, p.name, "process");
    addCell(row, p.type || "—", "type");
    const st = addCell(row, p.status, "state " + statusClass(p.status.toUpperCase()));
    st.setAttribute("aria-label", "Status: " + p.status);
    const sev = addCell(row, p.severity, "pill " + severityClass(p.severity));
    sev.setAttribute("aria-label", "Health: " + p.severity);
    addCell(row, duration(p.lag_seconds), p.lag_seconds >= assessment.thresholds.lag_warn_seconds ? "warn" : "");
    addCell(row, duration(p.checkpoint_age_seconds), p.checkpoint_age_seconds >= assessment.thresholds.checkpoint_warn_seconds ? "warn" : "");
    addCell(row, p.s3_delivery || "N/A");
    addCell(row, p.snowflake_ingest || "N/A");
    addCell(row, p.reasons.length ? p.reasons.join("; ") : "Within thresholds", "why");
    body.appendChild(row);
  }
  if (!processes.length) {
    const row = document.createElement("tr");
    addCell(row, "No processes match the filter.").colSpan = 9;
    body.appendChild(row);
  }
  el("count").textContent = processes.length + " of " + assessment.processes.length + " processes";
}

function renderHeader(a) {
  const s = a.summary;
  el("total").textContent = s.total;
  el("ok").textContent = s.ok;
  el("warning").textContent = s.warning;
  el("critical").textContent = s.critical;
  el("lag").textContent = duration(s.max_lag_seconds);
  el("maxchk").textContent = "Max time since checkpoint · " + duration(s.max_checkpoint_age_seconds);

  const types = {};
  for (const p of a.processes) types[p.type || "UNKNOWN"] = (types[p.type || "UNKNOWN"] || 0) + 1;
  el("mix").textContent = Object.entries(types).map(([t, n]) => n + " " + t.toLowerCase()).join(" · ");

  el("env").textContent = "ENVIRONMENT · " + safe(a.environment).toUpperCase();
  el("updated").textContent = "LAST SNAPSHOT · " + new Date(a.updated_at).toLocaleString();
  el("overall").textContent = "OVERALL · " + a.overall;
  el("overall").className = "overall " + severityClass(a.overall);

  // Honest freshness instead of a hard-coded "LIVE" label.
  const f = el("freshness");
  if (a.stale) {
    f.textContent = "▲ STALE DATA · " + duration(a.snapshot_age_seconds) + " old";
    f.className = "freshness bad";
  } else {
    f.textContent = "● DATA FRESH · " + duration(a.snapshot_age_seconds) + " old";
    f.className = "freshness ok";
  }

  const list = el("reasons");
  list.replaceChildren();
  for (const r of a.overall_reasons) {
    const li = document.createElement("li");
    li.textContent = r;
    list.appendChild(li);
  }

  const t = a.thresholds;
  el("thresholds").textContent = "Thresholds · lag " + t.lag_warn_seconds + "/" + t.lag_critical_seconds +
    "s · checkpoint " + t.checkpoint_warn_seconds + "/" + t.checkpoint_critical_seconds +
    "s · stale after " + (t.stale_after_seconds ? t.stale_after_seconds + "s" : "off");
}

async function load() {
  try {
    const response = await fetch("/api/assessment", { cache: "no-store" });
    if (!response.ok) throw new Error("HTTP " + response.status);
    const data = await response.json();
    if (!Array.isArray(data.processes) || !data.summary) throw new Error("Invalid assessment");
    assessment = data;
    renderHeader(data);
    clearError();
    draw();
  } catch (error) {
    showError("Assessment unavailable (" + error.message + "). Previous successful data, if any, is retained.");
  }
}

el("reload").addEventListener("click", load);
el("filter").addEventListener("input", draw);
el("status").addEventListener("change", draw);
el("health").addEventListener("change", draw);
load();
setInterval(load, 30000);
