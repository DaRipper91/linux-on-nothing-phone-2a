(() => {
  const api = () => window.go.gui.App;
  const rt = () => window.runtime;

  let state = null;
  let actions = [];
  let selectedFolder = "droidian";
  let selectedActionIdx = 0;
  let selectedInstallModeIdx = 0;

  const $ = (id) => document.getElementById(id);

  function badgeClass(b) {
    if (b === "SAFE") return "b-SAFE";
    if (b === "RECOMMENDED") return "b-RECOMMENDED";
    if (b === "REBOOT") return "b-REBOOT";
    if (b === "PC ONLY") return "b-PC";
    if (b === "WRITES PHONE") return "b-WRITES";
    if (b === "NOT SUITABLE") return "b-NOTSUITABLE";
    return "b-NA";
  }

  function appendTerm(text, cls = "") {
    const out = $("terminal-out");
    for (const line of String(text).split("\n")) {
      const span = document.createElement("span");
      let c = cls;
      if (!c) {
        const lo = line.toLowerCase();
        if (line.startsWith("$ ")) c = "t-cmd";
        else if (lo.includes("[ ok ]") || line.startsWith("✓") || lo.includes("verified")) c = "t-ok";
        else if (lo.includes("[fail]") || lo.includes("error") || lo.includes("missing") || lo.includes("panic")) c = "t-err";
        else if (lo.includes("[warn]") || lo.includes("[dry ]") || lo.includes("heads-up")) c = "t-warn";
      }
      if (c) span.className = c;
      span.textContent = line + "\n";
      out.appendChild(span);
    }
    out.scrollTop = out.scrollHeight;
  }

  function setBusyUI(busy, label = "") {
    $("glyph-wrap").classList.toggle("busy", busy);
    $("term-spinner").classList.toggle("running", busy);
    $("btn-stop").disabled = !busy;
    $("btn-run-selected").disabled = busy;
    if (label) $("term-label").textContent = label;
  }

  function setProgress(pct) {
    const clamped = Math.max(0, Math.min(100, pct));
    $("progress-fill").style.width = clamped.toFixed(1) + "%";
    $("term-pct").textContent = Math.round(clamped) + "%";
  }

  function openModal(id) {
    $("modal-backdrop").classList.remove("hidden");
    document.querySelectorAll(".modal").forEach((m) => m.classList.add("hidden"));
    $(id).classList.remove("hidden");
  }

  function closeModals() {
    $("modal-backdrop").classList.add("hidden");
    document.querySelectorAll(".modal").forEach((m) => m.classList.add("hidden"));
  }

  function renderPhone(phone) {
    const dot = $("pill-dot");
    dot.className = "pill-dot";
    if (phone.mode === "bootloader") dot.classList.add("ok");
    else if (["android", "linux", "recovery", "fastbootd"].includes(phone.mode)) dot.classList.add("warn");
    else if (["rescue", "several"].includes(phone.mode)) dot.classList.add("danger");

    $("pill-mode").textContent = (phone.mode || "none").toUpperCase();
    let sysText = phone.systemLabel || "System: unknown";
    if (phone.seen) sysText += ` (${phone.seen})`;
    $("pill-sys").textContent = sysText;
    $("phone-pill").title = phone.description || "";
  }

  function currentDistro() {
    return (state?.distros || []).find((d) => d.folder === selectedFolder) || state?.distros?.[0];
  }

  function renderDistros() {
    const list = $("distro-list");
    list.innerHTML = "";
    const distros = state.distros || [];
    $("distro-count").textContent = String(distros.length);

    for (const d of distros) {
      const el = document.createElement("div");
      el.className = "distro-item" + (d.folder === selectedFolder ? " active" : "") + (d.ready ? " ready" : "");
      const pct = d.total ? Math.round((100 * d.built) / d.total) : 0;
      el.innerHTML = `
        <div class="distro-top">
          <span class="distro-name">${d.name}</span>
          <span class="distro-steps">${d.built}/${d.total}</span>
        </div>
        <div class="distro-status">${d.status}</div>
        <div class="distro-bar"><div class="distro-bar-fill" style="width:${pct}%"></div></div>
      `;
      el.onclick = () => selectDistro(d.folder);
      list.appendChild(el);
    }

    const cur = currentDistro();
    if (cur) {
      $("brand-sub").textContent = `${cur.name} — ${cur.about} (${cur.built}/${cur.total} steps built)`;
      $("dc-name").textContent = cur.name;
      $("dc-about").textContent = cur.about;
      $("dc-meta").textContent = cur.ready ? "● Installer ready" : "○ Plan & checksums only (standalone WIP)";
      $("st-img").textContent = cur.hasImage ? (cur.imageBuilt ? "built (on disk)" : "not built yet") : "n/a";
      $("st-img").style.color = cur.imageBuilt ? "var(--safe)" : "var(--muted)";
      $("st-ready").textContent = cur.ready ? "READY" : "WIP";
      $("st-ready").style.color = cur.ready ? "var(--safe)" : "var(--warn)";
      $("st-next").textContent = cur.nextStepMsg || "--";
      $("st-next-wrap").onclick = () => {
        if (cur.nextStepNum >= 1 && cur.nextStepNum <= actions.length) {
          selectedActionIdx = cur.nextStepNum - 1;
          renderActions();
        }
      };
    }
  }

  function renderStatusStrip() {
    $("st-pass").textContent = state.passwordState;
    $("st-pass").style.color = state.passwordSet ? "var(--safe)" : "var(--warn)";
    const gb = state.diskFreeGB || 0;
    $("st-disk").textContent = gb.toFixed(1) + " GiB";
    $("st-disk").style.color = gb < state.minBuildGB ? "var(--danger)" : "var(--safe)";
    $("st-workroot").textContent = state.workRoot;
  }

  function renderActions() {
    const list = $("action-list");
    list.innerHTML = "";
    actions.forEach((a, idx) => {
      const row = document.createElement("div");
      row.className = "action-row" + (idx === selectedActionIdx ? " selected" : "") + (!a.available ? " disabled" : "");
      row.innerHTML = `
        <div class="action-left">
          <span class="action-key">${a.hotkey}</span>
          <span class="action-name">${a.name}</span>
        </div>
        <span class="badge ${badgeClass(a.badge)}">${a.badge}</span>
      `;
      row.onclick = () => { selectedActionIdx = idx; renderActions(); renderHint(); };
      row.ondblclick = () => { selectedActionIdx = idx; renderActions(); renderHint(); runSelectedAction(); };
      list.appendChild(row);
    });
    renderHint();
  }

  function renderHint() {
    const a = actions[selectedActionIdx];
    if (!a) return;
    $("hint-header").textContent = `STEP ${a.num}: ${a.name.toUpperCase()}`;
    const b = $("hint-badge");
    b.textContent = a.badge;
    b.className = "badge " + badgeClass(a.badge);
    $("hint-what").textContent = a.what;
    $("hint-safety").textContent = a.safety;
    $("hint-tip").textContent = a.tip;
    $("btn-run-selected").disabled = state?.busy || !a.available;
    $("btn-run-selected").textContent = a.available ? `Run: ${a.name}` : "Not Available Yet";
  }

  async function refreshAll() {
    state = await api().GetState();
    if (!state.distros.some((d) => d.folder === selectedFolder) && state.distros.length > 0) {
      selectedFolder = state.distros[0].folder;
    }
    actions = await api().GetActions(selectedFolder);
    renderPhone(state.phone);
    renderDistros();
    renderStatusStrip();
    renderActions();
    setBusyUI(state.busy, state.busy ? state.activeTask : undefined);
  }

  async function selectDistro(folder) {
    selectedFolder = folder;
    actions = await api().GetActions(selectedFolder);
    renderDistros();
    renderActions();
  }

  async function runSelectedAction() {
    const a = actions[selectedActionIdx];
    if (!a || !a.available || state?.busy) return;
    const cur = currentDistro();

    switch (a.key) {
      case "check": {
        setBusyUI(true, "Checking computer and phone...");
        const lines = await api().CheckComputer();
        appendTerm("\n=== Check computer and phone ===", "t-cmd");
        appendTerm(lines.join("\n"));
        setProgress(100);
        setBusyUI(false, "✓ Computer & phone check complete");
        await refreshAll();
        break;
      }
      case "scan": {
        await doRescan();
        openSetOSModal();
        break;
      }
      case "mode": {
        try {
          await api().RebootToBootloader();
        } catch (err) {
          appendTerm("\n" + String(err), "t-warn");
        }
        break;
      }
      case "files": {
        try {
          await api().StartVerifyFiles(cur.folder);
        } catch (err) {
          appendTerm(String(err), "t-err");
        }
        break;
      }
      case "plan": {
        const lines = await api().GetPlan(cur.folder);
        appendTerm("\n=== " + cur.name + " Install Plan ===", "t-cmd");
        appendTerm(lines.join("\n"));
        break;
      }
      case "setup": {
        openSetupModal();
        break;
      }
      case "build": {
        try {
          await api().StartBuild(cur.folder);
        } catch (err) {
          appendTerm(String(err), "t-err");
        }
        break;
      }
      case "install": {
        openInstallModal();
        break;
      }
      case "watch": {
        try {
          await api().StartWatch(cur.folder);
        } catch (err) {
          appendTerm(String(err), "t-err");
        }
        break;
      }
      case "grow": {
        $("grow-size").value = "";
        $("grow-err").classList.add("hidden");
        openModal("modal-grow");
        $("grow-size").focus();
        break;
      }
    }
  }

  async function doRescan() {
    $("pill-mode").textContent = "SCANNING...";
    const pv = await api().ScanPhone();
    if (state) state.phone = pv;
    renderPhone(pv);
    appendTerm(pv.description, "t-cmd");
    await refreshAll();
  }

  function openSetupModal() {
    $("setup-pass").value = "";
    $("setup-confirm").value = "";
    $("setup-ssh").checked = state?.sshOn !== false;
    $("setup-key-path").value = "";
    $("setup-err").classList.add("hidden");
    $("setup-short-warn").classList.add("hidden");

    const sel = $("setup-key-select");
    sel.innerHTML = '<option value="">— None / enter custom path below —</option>';
    for (const k of state?.discoveredKeys || []) {
      const opt = document.createElement("option");
      opt.value = k;
      opt.textContent = k;
      sel.appendChild(opt);
    }
    openModal("modal-setup");
    $("setup-pass").focus();
  }

  function openSetOSModal() {
    $("set-os-desc").textContent = state?.phone?.description || "";
    const grid = $("set-os-list");
    grid.innerHTML = "";
    for (const s of state?.systems || []) {
      const btn = document.createElement("button");
      btn.className = "sys-btn";
      btn.textContent = s.label;
      btn.onclick = async () => {
        await api().SetPhoneSystem(s.id);
        appendTerm(`Remembered system: ${s.label}`, "t-ok");
        closeModals();
        await refreshAll();
      };
      grid.appendChild(btn);
    }
    openModal("modal-set-os");
  }

  function openInstallModal() {
    const cur = currentDistro();
    $("install-title").textContent = `${cur.name} — Choose Install Mode`;
    $("install-phone-note").textContent = state.phone.description;
    $("install-err").classList.add("hidden");

    const rec = cur.modes.findIndex((m) => m.fit === "recommended");
    selectedInstallModeIdx = rec >= 0 ? rec : 0;

    document.querySelector('input[name="install-how"][value="dry"]').checked = true;
    updateRadioCards();
    renderInstallModes();
    openModal("modal-install");
  }

  function renderInstallModes() {
    const cur = currentDistro();
    const list = $("install-mode-list");
    list.innerHTML = "";
    cur.modes.forEach((m, idx) => {
      const el = document.createElement("div");
      el.className = "mode-item" + (idx === selectedInstallModeIdx ? " selected" : "");
      let bHTML = "";
      if (m.fit === "recommended") bHTML = '<span class="badge b-RECOMMENDED">RECOMMENDED</span>';
      else if (m.fit === "not suitable") bHTML = '<span class="badge b-NOTSUITABLE">NOT SUITABLE</span>';
      el.innerHTML = `<span>${m.name}</span>${bHTML}`;
      el.onclick = () => { selectedInstallModeIdx = idx; renderInstallModes(); };
      list.appendChild(el);
    });
    const sel = cur.modes[selectedInstallModeIdx];
    if (sel) {
      let msg = sel.about;
      if (sel.fit === "recommended") msg += "  Recommended for the system on your phone.";
      if (sel.fit === "not suitable") msg += "  NOT SUITABLE: this phone's startup files are Android's, so it would not start.";
      if (sel.needsSlot) msg += "  Requires active slot a.";
      $("install-mode-hint").textContent = msg;
    }
  }

  function updateRadioCards() {
    const isDry = document.querySelector('input[name="install-how"]:checked').value === "dry";
    $("opt-dry-card").classList.toggle("selected", isDry);
    $("opt-real-card").classList.toggle("selected", !isDry);
    const go = $("btn-install-go");
    go.textContent = isDry ? "Start Dry Run" : "Start Real Flash (Asks YES)";
    go.className = "btn " + (isDry ? "btn-primary" : "btn-danger");
  }

  async function openRescueModal() {
    const logs = await api().ListLogs();
    const list = $("log-list");
    list.innerHTML = "";
    $("log-preview").textContent = logs.length ? "Select a log file on the left to inspect it." : "No logs saved yet.";
    for (const entry of logs) {
      const el = document.createElement("div");
      el.className = "log-item";
      el.textContent = entry.name;
      el.title = `${entry.size} bytes · ${entry.modified}`;
      el.onclick = async () => {
        list.querySelectorAll(".log-item").forEach((x) => x.classList.remove("selected"));
        el.classList.add("selected");
        try {
          $("log-preview").textContent = await api().ReadLog(entry.name);
        } catch (err) {
          $("log-preview").textContent = String(err);
        }
      };
      list.appendChild(el);
    }
    openModal("modal-rescue");
  }

  function bindEvents() {
    $("btn-rescan").onclick = doRescan;
    $("btn-fetch").onclick = async () => {
      const cur = currentDistro();
      if (!cur) return;
      try { await api().StartFetchFiles(cur.folder); } catch (err) { appendTerm(String(err), "t-err"); }
    };
    $("btn-set-os").onclick = openSetOSModal;
    $("btn-unlock").onclick = () => openModal("modal-unlock");
    $("btn-rescue").onclick = openRescueModal;
    $("btn-help").onclick = () => openModal("modal-help");
    $("btn-run-selected").onclick = runSelectedAction;
    $("btn-clear-term").onclick = () => { $("terminal-out").innerHTML = ""; };
    $("btn-stop").onclick = () => api().StopTask();

    $("btn-theme").onclick = () => {
      const root = document.documentElement;
      const next = root.dataset.theme === "nothing-dark" ? "niflheim-dusk" : "nothing-dark";
      root.dataset.theme = next;
      try { localStorage.setItem("n2a-gui-theme", next); } catch (_) {}
    };

    document.querySelectorAll("[data-close]").forEach((b) => { b.onclick = closeModals; });

    $("setup-pass").oninput = () => {
      const v = $("setup-pass").value;
      $("setup-short-warn").classList.toggle("hidden", !(v.length > 0 && v.length < 6));
    };
    $("setup-key-select").onchange = () => {
      if ($("setup-key-select").value) $("setup-key-path").value = $("setup-key-select").value;
    };
    $("btn-setup-save").onclick = async () => {
      try {
        const notes = await api().ConfigureSetup(
          $("setup-ssh").checked,
          $("setup-pass").value,
          $("setup-confirm").value,
          $("setup-key-path").value.trim(),
          Number($("setup-size").value || 8)
        );
        closeModals();
        appendTerm("\n=== Session Password & SSH ===", "t-cmd");
        appendTerm(notes.join("\n"), "t-ok");
        await refreshAll();
      } catch (err) {
        $("setup-err").textContent = String(err);
        $("setup-err").classList.remove("hidden");
      }
    };

    document.querySelectorAll('input[name="install-how"]').forEach((r) => { r.onchange = updateRadioCards; });
    $("btn-install-go").onclick = async () => {
      const cur = currentDistro();
      const isDry = document.querySelector('input[name="install-how"]:checked').value === "dry";
      try {
        await api().StartInstall(cur.folder, selectedInstallModeIdx, isDry);
        closeModals();
      } catch (err) {
        $("install-err").textContent = String(err);
        $("install-err").classList.remove("hidden");
      }
    };

    $("btn-yes-abort").onclick = async () => {
      await api().SendInput("NO");
      api().StopTask();
      closeModals();
    };
    $("btn-yes-send").onclick = async () => {
      const val = $("yes-input").value.trim();
      await api().SendInput(val);
      closeModals();
    };
    $("yes-input").onkeydown = (e) => { if (e.key === "Enter") $("btn-yes-send").click(); };

    $("btn-reboot-watch").onclick = async () => {
      closeModals();
      try {
        await api().RebootAndWatch(selectedFolder);
      } catch (err) {
        appendTerm(String(err), "t-err");
      }
    };

    $("btn-grow-go").onclick = async () => {
      try {
        await api().StartGrow($("grow-size").value.trim());
        closeModals();
      } catch (err) {
        $("grow-err").textContent = String(err);
        $("grow-err").classList.remove("hidden");
      }
    };

    const launchTelnet = async () => {
      closeModals();
      $("rescue-banner").classList.add("hidden");
      try { await api().StartRescueTelnet(); } catch (err) { appendTerm(String(err), "t-err"); }
    };
    $("btn-r-telnet").onclick = launchTelnet;
    $("btn-banner-telnet").onclick = launchTelnet;

    $("btn-r-crash").onclick = async () => {
      closeModals();
      setBusyUI(true, "Pulling scrubbed crash logs over SSH...");
      try {
        const lines = await api().PullCrashLogs();
        appendTerm("\n=== Scrubbed Crash Logs ===", "t-cmd");
        appendTerm(lines.join("\n"));
      } catch (err) {
        appendTerm(String(err), "t-err");
      }
      setBusyUI(false, "Ready");
    };

    $("btn-r-verify-backup").onclick = async () => {
      try {
        const list = await api().ListBackups();
        if (!list.length) {
          appendTerm("\nNo partition backups with SHA256SUMS found under workshop/backup/.", "t-warn");
          return;
        }
        closeModals();
        setBusyUI(true, `Verifying backup ${list[0].name}...`);
        const res = await api().VerifyBackup(list[0].name);
        appendTerm("\n=== Partition Backup Verification ===", "t-cmd");
        appendTerm(res.lines.join("\n"), res.ok ? "t-ok" : "t-warn");
        setProgress(100);
        setBusyUI(false, res.ok ? "✓ Backup verified" : "⚠ Backup verification finished with warnings");
      } catch (err) {
        appendTerm(String(err), "t-err");
        setBusyUI(false, "Ready");
      }
    };

    $("btn-r-backup-dry").onclick = async () => {
      closeModals();
      try { await api().StartPartitionBackup(true, false, ""); } catch (err) { appendTerm(String(err), "t-err"); }
    };

    $("btn-r-report").onclick = async () => {
      try {
        const lines = await api().ExportBugReport();
        appendTerm("\n=== Scrubbed Bug Report ===", "t-cmd");
        appendTerm(lines.join("\n"), "t-ok");
        await openRescueModal();
      } catch (err) {
        appendTerm(String(err), "t-err");
      }
    };

    $("term-form").onsubmit = async (e) => {
      e.preventDefault();
      const inp = $("term-input");
      const val = inp.value;
      const wasPw = inp.type === "password";
      inp.value = "";
      inp.type = "text";
      if (!wasPw && val) appendTerm("> " + val, "t-cmd");
      try {
        await api().SendInput(val);
      } catch (err) {
        appendTerm(String(err), "t-warn");
      }
    };

    document.addEventListener("keydown", (e) => {
      if (!$("modal-backdrop").classList.contains("hidden")) {
        if (e.key === "Escape" && $("modal-yes").classList.contains("hidden")) closeModals();
        return;
      }
      if (document.activeElement === $("term-input")) return;
      if (e.key === "ArrowDown" || e.key === "j") {
        selectedActionIdx = (selectedActionIdx + 1) % actions.length;
        renderActions();
      } else if (e.key === "ArrowUp" || e.key === "k") {
        selectedActionIdx = (selectedActionIdx - 1 + actions.length) % actions.length;
        renderActions();
      } else if (e.key >= "1" && e.key <= "9") {
        selectedActionIdx = Number(e.key) - 1;
        renderActions();
      } else if (e.key === "0" && actions.length >= 10) {
        selectedActionIdx = 9;
        renderActions();
      } else if (e.key === "Enter") {
        runSelectedAction();
      } else if (e.key === "?") {
        openModal("modal-help");
      }
    });
  }

  function subscribeRuntime() {
    rt().EventsOn("phone:updated", (pv) => {
      if (state) state.phone = pv;
      renderPhone(pv);
    });

    rt().EventsOn("task:update", async (ev) => {
      if (ev.kind === "start") {
        $("rescue-banner").classList.add("hidden");
        $("glyph-wrap").classList.remove("alert");
        setProgress(0);
        setBusyUI(true, ev.label || "Running...");
      } else if (ev.kind === "log") {
        if (ev.line) appendTerm(ev.line);
        if (ev.password) {
          $("term-input").type = "password";
          $("term-input").focus();
        }
      } else if (ev.kind === "progress") {
        if (ev.label) $("term-label").textContent = ev.label;
        if (ev.hasPercent) setProgress(ev.percent);
        if (ev.line) appendTerm(ev.line);
      } else if (ev.kind === "rescue") {
        $("glyph-wrap").classList.add("alert");
        $("rescue-banner").classList.remove("hidden");
        if (ev.label) $("term-label").textContent = ev.label;
        if (ev.line) appendTerm(ev.line, "t-err");
      } else if (ev.kind === "prompt") {
        $("yes-prompt-text").textContent = ev.prompt;
        $("yes-input").value = "";
        openModal("modal-yes");
        $("yes-input").focus();
      } else if (ev.kind === "done") {
        if (ev.hasPercent) setProgress(ev.percent);
        setBusyUI(false, (ev.ok ? "✓ " : "✗ ") + (ev.label || "Done"));
        if (ev.logPath) appendTerm("Log: " + ev.logPath, "t-cmd");
        if (ev.askReboot) {
          $("reboot-log-path").textContent = ev.logPath || "";
          openModal("modal-reboot");
        }
        await refreshAll();
      }
    });
  }

  async function init() {
    try {
      const saved = localStorage.getItem("n2a-gui-theme");
      if (saved === "niflheim-dusk" || saved === "nothing-dark") {
        document.documentElement.dataset.theme = saved;
      }
    } catch (_) {}

    bindEvents();
    subscribeRuntime();
    await refreshAll();
    appendTerm("Nothing Phone (2a) Go Wails Desktop GUI ready. Scanning USB...", "t-ok");
    doRescan();
  }

  window.addEventListener("DOMContentLoaded", init);
})();
