// Keep accounts apart from Claude Code (#9811): the Claude provider's
// accounts all kept in magpie's own folders, and Claude Code's own sign-in
// on this computer never read or switched (provider.SetClaudeIsolated
// through provider/isolated). It takes effect at once, as Only switch
// does. app.js imports this when a Claude editor's Advanced draws
// (apartRow), and chooseSheet when Claude's sign-in opens, so it
// weighs nothing on the core or on any other sign-in. With Only switch on, the
// opposite ask, it isn't offered.
window.apartField = function (p) {
  const [l, c] = tick(t("Keep accounts apart from Claude Code"), !!p.isolated);
  c.onchange = () => accountAction("provider/isolated", { id: p.id, isolated: c.checked },
    t(c.checked ? "magpie no longer reads or switches Claude Code's own sign-in" : "magpie reads and switches Claude Code's sign-in again"));
  return field(t("Claude Code's sign-in"), l, t("magpie never reads or switches Claude Code's own sign-in: each account is signed in in magpie, and the order only says which the gateway uses first."));
};

// Downloading Claude Code automatically is removed. Only the local button
// to delete a copy magpie downloaded in an older version remains.
window.claudeDlField = function (bare) {
  const box = el("div", "stack claude-dl");
  const draw = () => {
    box.replaceChildren();
    if (prefs && prefs.claudeCodeKept) {
      const del = el("button", "text danger", t("Delete downloaded Claude Code"));
      del.onclick = async () => {
        try {
          prefs = state.settings = await writingPrefs(api("claude-code/remove", {}));
          status(t("Deleted the Claude Code magpie downloaded"));
        } catch (e) { statusTErr(e); }
        draw();
      };
      box.append(del);
    }
  };
  draw();
  return bare ? box : field("Claude Code", box);
};
// claudeDlRow: the same switch in Claude's sign-in sheet (chooseSheet),
// under its proxy (Alex on Discord): a user with no Claude subscription
// yet has no editor to find it in, and that sign-in is where magpie
// downloads Claude Code. Settings not read yet, it comes in once they are.
window.claudeDlRow = function () {
  if (prefs) return claudeDlField(true);
  const at = el("span");
  loadSettings().then(() => { if (at.isConnected && prefs) at.replaceWith(claudeDlField(true)); }, () => {});
  return at;
};
window.claudeRows = async function (p, at) {
  if (!prefs) await loadSettings().catch(() => {});
  if (at.isConnected) at.replaceWith(...(p.switchOnly ? [] : apartField(p)), ...(prefs ? claudeDlField() : []));
};
