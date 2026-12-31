# Terminal interaction

[Model.Update](../../internal/tui/update.go) owns mutations. A Tea command must
capture a context, immutable arguments and an operation ID, not a pointer to a
page. Return a typed result. In particular, the browser's navigation and
transfer jobs have independent generations: finishing one must not invalidate
the other. A deferred refresh waits for pending navigation.

| Package under internal/tui | Owns |
| --- | --- |
| root | Application lifetime, page transitions, shared notices, SFTP commands and result dispatch |
| tunnels | Snapshot, current row, available actions, detail and table rendering, traffic history |
| wizard | Host picker, form fields and pending remote bind. Only the root commits a submitted draft |
| browser | Side-specific paths, selections, row budget, columns, preview and progress |
| prompt | The one active authentication challenge, its private text and expiry |
| components | Input bindings, cell measurement, text sanitizing, selection, masked dialogs |
| theme | Palette and terminal styles |

## Reading the screen

- [Route rendering](../../internal/tui/components/route.go) is shared by the
  wizard and both tunnel layouts. Fit the plain endpoints first; the listener
  always comes first, including Remote forwards. The live preview reads the
  draft without committing it or authorizing a bind.
- Connection time starts at the latest attempt, not row creation. The traffic
  graph shows combined TX and RX rates, scaled to the visible peak using a
  square root. Blank cells have no measurement; dots mean measured zero.
  Wide terminals stretch the 120-sample history without inventing samples.
- SFTP commands follow the selected entry and focused side. The result dialog
  instead follows the original request: changing focus during a transfer must
  not reverse the displayed direction. Keep the outcome and acknowledgement
  visible when the details scroll.
- Text fixtures record geometry. Use [cell assertions](../../internal/tui/surface_test.go)
  for colors, including the cells after an inline badge or a selected row.

## Adding an action

1. Resolve the owning [input layer](../../internal/tui/keys.go). From front to
   back: quit, authentication, acknowledged notice, approval, help, page.
   Keep rendering, paste and key handling consistent. Never accept a hidden
   confirmation on a terminal below the minimum size.
2. Use the selected snapshot's ID. In the tunnel list, add a binding to
   [actions](../../internal/tui/tunnels/actions.go) so help and dispatch agree.
3. Keep untrusted names and messages separate from styling. Sanitize before
   applying styles; measure terminal cells, not bytes. Reserve footer and drawer
   space before computing visible rows. Use the same row budget for scrolling.
4. Test the owner directly. Use the root for focus changes, stale results and
   resize races. Check [visual fixtures and real terminal input](../testing.md).
