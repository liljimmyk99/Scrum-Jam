# Scrum Jam as a Microsoft Teams app

The site itself, shown in a Teams tab. There is no bot, no sign-in and no Teams SDK: Teams frames the public site, and the app lets it because `TEAMS_TAB=1` (set in `compose.yaml`) allows the Teams and Microsoft 365 hosts in the CSP `frame-ancestors` (`docs/security.md`).

| File | What |
|---|---|
| `manifest.json` | app manifest, schema v1.31; `{{HOST}}` stands for the public hostname |
| `color.png`, `outline.png` | 192x192 color and 32x32 white-on-transparent icons, drawn by `tools/teamsapp` (`make teams-icons` redraws them) |

The manifest has two static tabs, both opening `https://{{HOST}}/`:

- **personal**: Scrum Jam in the Teams app bar, for one person.
- **shared** (team and group chat scopes): a tab in a channel, a group chat or a meeting chat, the meeting details, and the in-meeting side panel and stage.

There is no configurable tab: its configuration page must call the Teams SDK (`pages.config.setConfig`), which would mean shipping Microsoft's script (see Known limits).

## Build the package

```bash
make teams HOST=scrumjam.example.com    # writes bin/scrumjam-teams.zip
```

`HOST` is the hostname only (no `https://`, port or path). The tool checks it, fills the manifest and zips it with the icons. The `id` in the manifest is fixed; keep it, so a new upload updates the app instead of adding a second one. Raise `version` when you change the manifest.

## Sideload it (custom app)

Uploading custom apps must be allowed for you: in the Teams admin center, **Teams apps > Setup policies** (Upload custom apps) and **Manage apps > Org-wide app settings** (Let users interact with custom apps). Your Microsoft 365 admin may have to do this.

1. Teams > **Apps** > **Manage your apps** > **Upload an app** > **Upload a custom app**, and pick `bin/scrumjam-teams.zip`. (Or **Upload an app to your org's app catalog**, if you are an admin, so the team can find it under Built for your org.)
2. **Add** opens the personal tab. To put it in a channel, chat or meeting: the **+** at the top of it (or **Apps** in a meeting) > Scrum Jam.
3. In a meeting, open it from **Apps** to get the side panel; share it to the stage from there, or share the Teams window as usual.

Microsoft's guide: <https://learn.microsoft.com/microsoftteams/platform/concepts/deploy-and-publish/apps-upload>.

## Check

On the server's public hostname (`docs/deploy.md`, Verify from outside):

```bash
curl -sI https://$H/ | grep -i -e content-security-policy -e x-frame-options
```

The CSP ends with `frame-ancestors https://teams.microsoft.com …` and there is no `X-Frame-Options`. With `TEAMS_TAB` off it ends with `frame-ancestors 'none'` and `X-Frame-Options: DENY`, and Teams shows a blank tab or a "refused to connect" page.

## How the site behaves in a tab

- **Storage is per host.** Browsers keep a framed site's `localStorage` and `sessionStorage` apart from the same site opened directly, so stats and saved games in Teams are separate from those in a browser tab (and from the Teams desktop app's). The app sets no cookies, so third-party cookie blocking does not matter.
- **Rooms work.** The room socket goes to the site's own host, so its `Origin` check passes; seat tokens are in the tab's `sessionStorage`.
- **Copying** (results, room links) may be blocked in the frame; the page then shows the text to select instead.
- **Links** inside the app stay in the tab (only `{{HOST}}` is in `validDomains`). The app has no links to other sites; a test requires any future one to use `target="_blank" rel="noopener"`.
- **Authoring** (`/author.html`) refuses to be framed even with `TEAMS_TAB=1`; use a browser.

## Known limits

- **Teams expects the Teams SDK.** Microsoft's tab requirements say a tab page must load the Teams JavaScript library and call `app.initialize()`; without it Teams shows the page but, after about 30 seconds, a "There was a problem reaching this app" banner above it. The SDK is not used because AGENTS.md rules out third-party scripts. If the banner is too annoying, the option is a pinned copy of `@microsoft/teams-js` served from the site itself (no CDN), loaded only on a Teams entry page; that needs an AGENTS.md change.
- **No theme or context from Teams** (light/dark, meeting id, user): that also needs the SDK. The app stays dark.
- **Side panel is narrow** (about 320 px); games are laid out for a phone width at least, but a shared screen or the stage is better for the board games.
- Not tried on Teams for government clouds (`*.teams.microsoft.us`), which are not in the frame allowlist.
