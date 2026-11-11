<script>
  import { onMount } from "svelte";
  import { api, money, thisMonth } from "./api.js";

  let me = null;
  let page = "plan";
  let error = "";
  let email = "";
  let password = "";
  let pendingMsg = "";
  let loginMode = "login";

  let month = thisMonth();
  let plan = null;
  let accounts = [];
  let drafts = [];
  let users = [];
  let tokens = [];
  let newToken = "";

  function applyHash() {
    const h = typeof location !== "undefined" ? location.hash.replace(/^#/, "") : "";
    if (!h) return;
    if (h.startsWith("confirm")) {
      page = "confirm";
      const id = Number(h.split("/")[1]);
      if (id && drafts.length) {
        const d = drafts.find((x) => x.id === id);
        if (d) openDraft(d);
      }
      return;
    }
    page = h;
  }

  onMount(() => {
    applyHash();
    if (typeof window !== "undefined") window.addEventListener("hashchange", applyHash);
    loadMe();
  });

  async function loadMe() {
    error = "";
    try {
      me = await api("/v1/me");
      await refresh();
    } catch {
      me = null;
    }
  }

  async function refresh() {
    if (!me) return;
    error = "";
    try {
      const [p, a, d] = await Promise.all([
        api(`/v1/plan?month=${month}`),
        api("/v1/accounts"),
        api("/v1/drafts"),
      ]);
      plan = p;
      accounts = a;
      drafts = d;
      if (me.is_admin) users = await api("/v1/admin/users");
      tokens = await api("/v1/tokens");
      applyHash();
    } catch (e) {
      error = e.message;
    }
  }

  async function register() {
    error = "";
    pendingMsg = "";
    try {
      const u = await api("/v1/auth/register", { method: "POST", body: { email, password } });
      if (u.status === "pending") {
        pendingMsg = "Registered. Wait for admin approval.";
        return;
      }
      await login();
    } catch (e) {
      error = e.message;
    }
  }

  async function login() {
    error = "";
    try {
      me = await api("/v1/auth/login", { method: "POST", body: { email, password } });
      page = "plan";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  async function logout() {
    await api("/v1/auth/logout", { method: "POST", body: {} });
    me = null;
    plan = null;
  }

  async function approve(id) {
    await api(`/v1/admin/users/${id}/approve`, { method: "POST", body: {} });
    await refresh();
  }

  async function reject(id) {
    await api(`/v1/admin/users/${id}/reject`, { method: "POST", body: {} });
    await refresh();
  }

  let acctName = "", acctType = "checking", acctCur = "BOB", acctStart = "0";
  async function addAccount() {
    error = "";
    try {
      await api("/v1/accounts", {
        method: "POST",
        body: {
          name: acctName,
          type: acctType,
          currency: acctCur,
          starting_balance: Math.round(parseFloat(acctStart || "0") * 100),
        },
      });
      acctName = "";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  let groupName = "";
  async function addGroup() {
    try {
      await api("/v1/category-groups", { method: "POST", body: { name: groupName } });
      groupName = "";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  let catGroup = "", catName = "", catCur = "BOB";
  async function addCategory() {
    try {
      await api("/v1/categories", {
        method: "POST",
        body: { group_id: Number(catGroup), name: catName, currency: catCur },
      });
      catName = "";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  const assignAmt = {};
  async function assign(categoryId) {
    const raw = assignAmt[categoryId] || "0";
    try {
      await api("/v1/assign", {
        method: "POST",
        body: { category_id: categoryId, month, amount: Math.round(parseFloat(raw) * 100) },
      });
      assignAmt[categoryId] = "";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  let confirmDraft = null;
  let confirmAccount = "";
  let confirmCategory = "";
  let confirmAmount = "";
  let confirmDate = "";
  let confirmCover = "";
  let confirmResult = null;

  $: if (confirmDraft && page === "confirm") {
    const d = confirmDraft;
    const sameCurAcct = accounts.find((a) => !d.currency || a.currency === d.currency);
    if (!confirmAccount) confirmAccount = String(d.account_id || sameCurAcct?.id || accounts[0]?.id || "");
    const sameCurCat = allCats.find((c) => !d.currency || c.currency === d.currency);
    if (!confirmCategory) confirmCategory = String(d.suggested_category_id || sameCurCat?.id || "");
  }

  function openDraft(d) {
    confirmResult = null;
    confirmCover = "";
    confirmAmount = d.amount != null ? (d.amount / 100).toFixed(2) : "";
    confirmDate = new Date().toISOString().slice(0, 10);
    confirmAccount = "";
    confirmCategory = "";
    confirmDraft = d;
    page = "confirm";
    if (typeof location !== "undefined") location.hash = "confirm";
  }

  async function doConfirm() {
    error = "";
    try {
      const body = {
        account_id: Number(confirmAccount),
        category_id: Number(confirmCategory),
        amount: Math.round(parseFloat(confirmAmount) * 100),
        date: confirmDate,
      };
      if (confirmCover) body.cover_from_category_id = Number(confirmCover);
      confirmResult = await api(`/v1/drafts/${confirmDraft.id}/confirm`, { method: "POST", body });
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  async function dismissDraft() {
    await api(`/v1/drafts/${confirmDraft.id}`, { method: "DELETE" });
    confirmDraft = null;
    go("inbox");
    await refresh();
  }

  let txnAccount = "", txnCat = "", txnAmt = "", txnDate = "", txnPayee = "";
  async function addTxn() {
    try {
      await api("/v1/transactions", {
        method: "POST",
        body: {
          account_id: Number(txnAccount),
          category_id: txnCat ? Number(txnCat) : null,
          amount: Math.round(parseFloat(txnAmt) * 100),
          date: txnDate,
          payee: txnPayee,
        },
      });
      txnAmt = "";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  let xFrom = "", xTo = "", xAmt = "";
  async function transfer() {
    try {
      await api("/v1/transfers", {
        method: "POST",
        body: {
          from_account_id: Number(xFrom),
          to_account_id: Number(xTo),
          amount: Math.round(parseFloat(xAmt) * 100),
        },
      });
      xAmt = "";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  let recAcct = "", recBal = "";
  async function reconcile() {
    try {
      await api(`/v1/accounts/${recAcct}/reconcile`, {
        method: "POST",
        body: { balance: Math.round(parseFloat(recBal) * 100) },
      });
      recBal = "";
      await refresh();
    } catch (e) {
      error = e.message;
    }
  }

  let tokenName = "agent";
  async function createToken() {
    const t = await api("/v1/tokens", { method: "POST", body: { name: tokenName } });
    newToken = t.token;
    await refresh();
  }

  $: allCats = (plan?.groups || []).flatMap((g) => g.categories || []);
  $: rta = (c) => (plan?.ready_to_assign || []).find((x) => x.currency === c)?.amount ?? 0;

  function go(p) {
    page = p;
    error = "";
    if (typeof location !== "undefined") location.hash = p;
  }

  function shiftMonth(delta) {
    const [y, m] = month.split("-").map(Number);
    const d = new Date(y, m - 1 + delta, 1);
    month = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
    refresh();
  }

  function monthLabel(ym) {
    const [y, m] = ym.split("-").map(Number);
    return new Date(y, m - 1, 1).toLocaleString("en", { month: "long", year: "numeric" });
  }

  function pillClass(n) {
    if (n < 0) return "neg";
    if (n === 0) return "zero";
    return "pos";
  }

  function rtaClass(n) {
    if (n < 0) return "neg";
    if (n === 0) return "zero";
    return "";
  }
</script>

{#if !me}
  <div class="auth-wrap">
    <div class="auth">
      <h1>Budget</h1>
      <p class="muted">Give every boliviano and dollar a job. Agents write in; you confirm.</p>
      <div class="row tabs">
        <button class:ghost={loginMode !== "login"} onclick={() => (loginMode = "login")}>Sign in</button>
        <button class:ghost={loginMode !== "register"} onclick={() => (loginMode = "register")}>Register</button>
      </div>
      <form onsubmit={(e) => { e.preventDefault(); (loginMode === "login" ? login : register)(); }}>
        <label>Email <input type="email" bind:value={email} required /></label>
        <label>Password <input type="password" bind:value={password} minlength="8" required /></label>
        {#if error}<p class="bad">{error}</p>{/if}
        {#if pendingMsg}<p class="good">{pendingMsg}</p>{/if}
        <button type="submit">{loginMode === "login" ? "Sign in" : "Register"}</button>
      </form>
    </div>
  </div>
{:else}
  <div class="shell">
    <aside class="sidebar">
      <div class="brand">
        <strong>Budget</strong>
        <span>{me.email}</span>
      </div>
      <a href="#plan" class:active={page === "plan"} onclick={(e) => { e.preventDefault(); go("plan"); }}>Plan</a>
      <a href="#inbox" class:active={page === "inbox" || page === "confirm"} onclick={(e) => { e.preventDefault(); go("inbox"); }}>
        Inbox
        {#if drafts.length}<span class="badge">{drafts.length}</span>{/if}
      </a>
      <a href="#accounts" class:active={page === "accounts"} onclick={(e) => { e.preventDefault(); go("accounts"); }}>All Accounts</a>
      <a href="#settings" class:active={page === "settings"} onclick={(e) => { e.preventDefault(); go("settings"); }}>Settings</a>
      {#if me.is_admin}
        <a href="#admin" class:active={page === "admin"} onclick={(e) => { e.preventDefault(); go("admin"); }}>Admin</a>
      {/if}

      <div class="section">CASH</div>
      {#each accounts as a}
        <div class="acct">
          <span>{a.name}</span>
          <span class="bal">{money(a.balance, a.currency)}</span>
        </div>
      {/each}

      <div class="grow"></div>
      <button class="nav ghost" onclick={logout} style="color:#e8ebf7;border-color:#3a4278;">Sign out</button>
      <div class="foot">BOB and USD stay in one plan.</div>
    </aside>

    <div class="main">
      <header class="plan-header">
        <div class="month-nav">
          <button type="button" onclick={() => shiftMonth(-1)}>‹</button>
          <strong>{monthLabel(month)}</strong>
          <button type="button" onclick={() => shiftMonth(1)}>›</button>
        </div>
        <div class="rta-wrap">
          <div class="rta {rtaClass(rta('BOB'))}">
            <div>
              <div class="lbl">Ready to Assign · BOB</div>
              <div class="amt">{money(rta("BOB"), "BOB")}</div>
            </div>
          </div>
          <div class="rta {rtaClass(rta('USD'))}">
            <div>
              <div class="lbl">Ready to Assign · USD</div>
              <div class="amt">{money(rta("USD"), "USD")}</div>
            </div>
          </div>
        </div>
      </header>

      <div class="content">
        {#if error}<p class="bad">{error}</p>{/if}

        {#if page === "plan"}
          <table class="plan">
            <thead>
              <tr>
                <th>Category</th>
                <th class="num">Assigned</th>
                <th class="num">Activity</th>
                <th class="num">Available</th>
                <th class="num">Assign</th>
              </tr>
            </thead>
            <tbody>
              {#each plan?.groups || [] as g}
                <tr class="group"><td colspan="5">{g.name}</td></tr>
                {#each g.categories as c}
                  <tr>
                    <td>{c.name} <span class="muted">{c.currency}</span></td>
                    <td class="num">{money(c.assigned)}</td>
                    <td class="num">{money(c.activity)}</td>
                    <td class="num"><span class="pill {pillClass(c.available)}">{money(c.available)}</span></td>
                    <td class="num">
                      <form class="row" style="justify-content:flex-end;" onsubmit={(e) => { e.preventDefault(); assign(c.id); }}>
                        <input class="assign" placeholder="0.00" bind:value={assignAmt[c.id]} />
                      </form>
                    </td>
                  </tr>
                {/each}
              {/each}
            </tbody>
          </table>
          {#if !(plan?.groups || []).length}
            <p class="muted">Create category groups in Settings.</p>
          {/if}
        {/if}

        {#if page === "inbox"}
          <h1>Inbox</h1>
          {#if !drafts.length}<p class="muted">No drafts. Agents POST /v1/notes.</p>{/if}
          {#each drafts as d}
            <a class="inbox-item" href={"#confirm/" + d.id} onclick={() => openDraft(d)}>
              <div>{d.raw_text}</div>
              <div class="muted">
                {#if d.amount != null}{money(d.amount, d.currency)}{:else}unparsed{/if}
                {#if d.parse_error} · {d.parse_error}{/if}
              </div>
            </a>
          {/each}
        {/if}

        {#if page === "confirm" && confirmDraft}
          <h1>Confirm</h1>
          <div class="card">
            {#if confirmResult}
              {#if confirmResult.overspent}
                <p class="cover-note">Overspent. Available {money(confirmResult.available)}. Cover from another category on the plan, or leave it red.</p>
              {:else}
                <p class="good">Posted. Available {money(confirmResult.available)}.</p>
              {/if}
              <button type="button" onclick={() => { confirmDraft = null; go("inbox"); }}>Back to inbox</button>
            {:else}
              <form onsubmit={(e) => { e.preventDefault(); doConfirm(); }}>
                <p style="margin-top:0;font-size:1.05rem;">{confirmDraft.raw_text}</p>
                <div class="row" style="align-items:end;">
                  <label>Account
                    <select bind:value={confirmAccount} required>
                      {#each accounts as a}<option value={String(a.id)}>{a.name} ({a.currency})</option>{/each}
                    </select>
                  </label>
                  <label>Category
                    <select bind:value={confirmCategory} required>
                      {#each allCats as c}<option value={String(c.id)}>{c.name} ({c.currency})</option>{/each}
                    </select>
                  </label>
                  <label>Amount <input bind:value={confirmAmount} required /></label>
                  <label>Date <input type="date" bind:value={confirmDate} required /></label>
                  <label>Cover from
                    <select bind:value={confirmCover}>
                      <option value="">— leave red —</option>
                      {#each allCats as c}
                        {#if String(c.id) !== confirmCategory}
                          <option value={String(c.id)}>{c.name} ({money(c.available)} {c.currency})</option>
                        {/if}
                      {/each}
                    </select>
                  </label>
                </div>
                <div class="row" style="margin-top:1rem;">
                  <button type="button" class="green" onclick={doConfirm}>Confirm</button>
                  <button type="button" class="ghost" onclick={dismissDraft}>Dismiss</button>
                </div>
              </form>
            {/if}
          </div>
        {/if}

        {#if page === "accounts"}
          <h1>Accounts</h1>
          <table class="plan">
            <thead><tr><th>Name</th><th>Type</th><th>Currency</th><th class="num">Balance</th></tr></thead>
            <tbody>
              {#each accounts as a}
                <tr>
                  <td>{a.name}</td>
                  <td>{a.type}</td>
                  <td>{a.currency}</td>
                  <td class="num">{money(a.balance, a.currency)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
          <h2>Add transaction</h2>
          <form class="row" onsubmit={(e) => { e.preventDefault(); addTxn(); }}>
            <label>Account
              <select bind:value={txnAccount} required>
                {#each accounts as a}<option value={a.id}>{a.name}</option>{/each}
              </select>
            </label>
            <label>Category
              <select bind:value={txnCat}>
                <option value="">Ready to Assign</option>
                {#each allCats as c}<option value={c.id}>{c.name}</option>{/each}
              </select>
            </label>
            <label>Amount (+ in / − out) <input bind:value={txnAmt} required /></label>
            <label>Date <input type="date" bind:value={txnDate} required /></label>
            <label>Payee <input bind:value={txnPayee} /></label>
            <button type="submit">Save</button>
          </form>
          <h2>Transfer (same currency)</h2>
          <form class="row" onsubmit={(e) => { e.preventDefault(); transfer(); }}>
            <label>From
              <select bind:value={xFrom} required>{#each accounts as a}<option value={a.id}>{a.name}</option>{/each}</select>
            </label>
            <label>To
              <select bind:value={xTo} required>{#each accounts as a}<option value={a.id}>{a.name}</option>{/each}</select>
            </label>
            <label>Amount <input bind:value={xAmt} required /></label>
            <button type="submit">Transfer</button>
          </form>
          <h2>Reconcile</h2>
          <form class="row" onsubmit={(e) => { e.preventDefault(); reconcile(); }}>
            <label>Account
              <select bind:value={recAcct} required>{#each accounts as a}<option value={a.id}>{a.name}</option>{/each}</select>
            </label>
            <label>Actual balance <input bind:value={recBal} required /></label>
            <button type="submit">Set balance</button>
          </form>
        {/if}

        {#if page === "settings"}
          <h1>Settings</h1>
          <div class="card" style="margin-bottom:1rem;">
            <h2>Accounts</h2>
            <form class="row" onsubmit={(e) => { e.preventDefault(); addAccount(); }}>
              <label>Name <input bind:value={acctName} required /></label>
              <label>Type
                <select bind:value={acctType}>
                  <option>checking</option>
                  <option>savings</option>
                  <option>cash</option>
                </select>
              </label>
              <label>Currency
                <select bind:value={acctCur}><option>BOB</option><option>USD</option></select>
              </label>
              <label>Starting <input bind:value={acctStart} /></label>
              <button type="submit">Add account</button>
            </form>
          </div>
          <div class="card" style="margin-bottom:1rem;">
            <h2>Categories</h2>
            <form class="row" onsubmit={(e) => { e.preventDefault(); addGroup(); }}>
              <label>Group name <input bind:value={groupName} required /></label>
              <button type="submit">Add group</button>
            </form>
            <form class="row" onsubmit={(e) => { e.preventDefault(); addCategory(); }}>
              <label>Group
                <select bind:value={catGroup} required>
                  {#each plan?.groups || [] as g}<option value={g.id}>{g.name}</option>{/each}
                </select>
              </label>
              <label>Name <input bind:value={catName} required /></label>
              <label>Currency
                <select bind:value={catCur}><option>BOB</option><option>USD</option></select>
              </label>
              <button type="submit">Add category</button>
            </form>
          </div>
          <div class="card">
            <h2>Agent tokens</h2>
            <p class="muted">POST /v1/notes with Authorization: Bearer. Shown once.</p>
            {#if newToken}<p><code>{newToken}</code></p>{/if}
            <form class="row" onsubmit={(e) => { e.preventDefault(); createToken(); }}>
              <label>Name <input bind:value={tokenName} /></label>
              <button type="submit">New token</button>
            </form>
            <ul>
              {#each tokens as t}
                <li>{t.name} · {t.prefix}…</li>
              {/each}
            </ul>
          </div>
        {/if}

        {#if page === "admin" && me.is_admin}
          <h1>Users</h1>
          <table class="plan">
            <thead><tr><th>Email</th><th>Status</th><th></th></tr></thead>
            <tbody>
              {#each users as u}
                <tr>
                  <td>{u.email}</td>
                  <td>{u.status}{#if u.is_admin} · admin{/if}</td>
                  <td>
                    {#if u.status === "pending"}
                      <button type="button" onclick={() => approve(u.id)}>Approve</button>
                      <button type="button" class="ghost" onclick={() => reject(u.id)}>Reject</button>
                    {/if}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
      </div>
    </div>
  </div>
{/if}
