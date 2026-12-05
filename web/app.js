"use strict";
let snapshot = null;
const el = id => document.getElementById(id);
function safe(value) { return String(value ?? "—"); }
function statusClass(status) { return status === "RUNNING" ? "ok" : status === "ABENDED" ? "bad" : "attention"; }
function showError(message) { el("banner").textContent = message; el("banner").className = "error"; }
function clearError() { el("banner").textContent = ""; el("banner").className = ""; }
function addCell(row, value, className) {const cell = document.createElement("td"); cell.textContent=safe(value); if (className) cell.className = className; row.appendChild(cell);return cell;}
function draw() {
  if (!snapshot) return;
  const text = el("filter").value.trim().toLowerCase();
  const status = el("status").value;
  const processes = snapshot.processes.filter(p => (!text || p.name.toLowerCase().includes(text)) && (status === "all" || p.status.toUpperCase() === status));
  const body = el("rows"); body.replaceChildren();
  for (const p of processes) {
    const row = document.createElement("tr");
    addCell(row, p.name, "process");
    const cell = addCell(row, p.status, "state " + statusClass(p.status.toUpperCase()));
    cell.setAttribute("aria-label", "Status: " + p.status);
    addCell(row, p.lag_seconds + " s", p.lag_seconds > 60 ? "warn" : "");
    addCell(row, p.checkpoint_age_seconds + " s");
    addCell(row, p.s3_delivery || "N/A");
    addCell(row, p.snowflake_ingest || "N/A");
    body.appendChild(row);
  }
  if (!processes.length) {const row=document.createElement("tr");const cell=addCell(row,"No processes match the filter.");cell.colSpan=6;body.appendChild(row);}
  el("count").textContent = processes.length + " of " + snapshot.processes.length + " processes";
}
async function load() {
  try {
    const response=await fetch("/api/health",{cache:"no-store"});
    if(!response.ok) throw new Error("HTTP " + response.status);
    const data=await response.json();
    if(!Array.isArray(data.processes)) throw new Error("Invalid snapshot");
    snapshot=data;
    const running=data.processes.filter(p=>p.status.toUpperCase()==="RUNNING").length;
    el("total").textContent=data.processes.length;
    el("running").textContent=running;
    el("unhealthy").textContent=data.processes.length-running;
    el("lag").textContent=Math.max(0,...data.processes.map(p=>p.lag_seconds));
    el("env").textContent="ENVIRONMENT · " + safe(data.environment).toUpperCase();
    el("updated").textContent="LAST SNAPSHOT · " + new Date(data.updated_at).toLocaleString();
    clearError(); draw();
  } catch(error) { showError("Snapshot unavailable (" + error.message + "). Previous successful data, if any, is retained."); }
}
el("reload").addEventListener("click",load);
el("filter").addEventListener("input",draw);
el("status").addEventListener("change",draw);
load();setInterval(load,30000);
