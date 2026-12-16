# AI Logs
This file provides summarized version of all interaction between AI and developers.

**Used AI model**: Gemini 4 Auto.  
**System prompt**: I prefer short, concise responses.

## Implementing Screen Navigation in Tview
**Prompt**: How to implement navigation of different widgets with `rivo/tview` in Go?

**AI Suggestion**:
- Use `tview.Pages` as root layout manager
- Wrap each widget to its own struct or exposes a `tview.Primitive`
- Provided example implementation of suggested concept

**Accepted**: Using `tview.Pages` for navigation implementation.

**Changed**:
- Wrapping widgets as struct -> Return built widgets as `tview.Primitive` for simplicity

## Implementing Error Popup
**Prompt**: How to implement a error popup on submitting login or register?

**AI Suggestion**:
- Use `tview.NewModal()` layed on top of `tview.Pages`
- Show error on validation failure
- When comfirmed, remove or hide the modal and return back to the form
- Provided example implementation of suggested concept

**Accepted**:
- Using `tview.NewModal()` for error popup
- Handle popup on validation failure and return appropriately

**Changed**:
- Getting input fields via GetFormItemByLabel and type casting -> Set them on input change instead

## Checking `current_chapter` <= `total_chapters` using trigger in SQLite
**Prompt**: Provides hint on checking `user_library.current_chapter` <= `manga.total_chapters` using trigger in SQLite.

**AI Suggestions**:
- Use `NEW.current_chapter` and `NEW.manga_id` to look up matching row in `manga`
- Do the lookup inside BEGIN..END block, since WHEN does not support subquery
- Abort on invalid update
- Quick note on schema syntax, such as auto-incrementing primary key and foreign key syntax

**Accepted**:
- Using `NEW.current_chapter` and `NEW.manga_id` to lookup matching row
- Do the lookup inside BEGIN..END block
- Abort on invalid update
- Fix auto-increment and foreign key syntax

## SQLite Schema Syntax Error
**Attached Files**:
- ./cmd/backend/schema.sql
- ./cmd/backend/db.go

**Prompt**: Running `go run ./cmd/backend/` yields "near ".": syntax error". Where's the syntax error? Is the problem lies in the schema or the database code?

**AI Suggestions**:
- The syntax is in the schema file on the foreign key line that reference manga
- SQLite does not allow schema prefix in FOREIGN KEY clause; expect single table-name instead
- To fix it:
  - Remove `catalog.` from the foreign key or drop cross-database foreign key
  - Fix UNIQUE constraints on `user_library` since seperate UNIQUE constraints mean each user can only have one manga and each manga belong to only one user
  - Verify fixes by running `go run ./cmd/backend/`

**Accepted**:
- Removing `catalog.` from the foreign key
- Fixing UNIQUE constraints on `user_library`
- Verifying fixes

## Fixing Nil Pointer Deference Error
**Attached Files**:
- ./cmd/tui/discover.go
- ./cmd/tui/main.go
- ./cmd/tui/api.go

**Prompt**: Sending search query yields Nil pointer deference error. What happened?

**AI Suggestions**:
- Nil tview.List was added to searchGrid when ShowMangaList returned an error
- client is declared as nil pointer
- Like root causes of API error:
  - Over-escaped path when escaping url
  - Nil-response target
- Watch out for in CallAPI:
  - Missing response unmarshalling
  - Loop variable capture

**Accepted**:
- Checking nil tview.List in ShowMangaList
- Explicit declaration of client
- Fixing over-escaped url path
- Fixing nil-response target
- Fixing loop variable capture

## Identify Issues and Fixes from Report and Spec
**Attached Files**:
- ./cmd/tui/library.go
- ./cmd/tui/discover.go
- ./cmd/tui/discussion.go
- ./cmd/tui/entry.go
- Report
- Lab document

**Prompt**: Identify major code issues based on the technical report and project specification, and suggest fixes to satisfy both.

**AI Suggestions**:
- Flagged unsafe UI updates from background goroutines and duplicate TCP listeners
- Flagged incorrect client-side TCP progress pushes and missing TCP/UDP auth/subscribe handshakes
- Flagged chapter bound/state bugs, wrong library detail endpoint, and broken chat room lifecycle/navigation
- Flagged report placeholders and inconsistencies across sections

**Accepted**:
- Centralize TCP/UDP/WebSocket updates via `app.QueueUpdateDraw`
- Make the server push TCP progress updates after HTTP `PUT`
- Send TCP auth and UDP subscribe handshakes on login, fix chapter bounds/state and `/api/manga/:id` calls, wire chat room creation/teardown, and fill report verification placeholders

## Generate Updated Major TUI Files
**Attached Files**:
- ./cmd/tui/library.go
- ./cmd/tui/entry.go
- ./cmd/tui/discussion.go
- ./cmd/tui/discover.go

**Prompt**: Generate code following the suggested fixes for the major TUI files and explain what changed and why.

**AI Suggestions**:
- Provided refactored TUI files with a single TCP listener and `app.QueueUpdateDraw` UI dispatch
- Added TCP/UDP login/logout handshakes and in-app notification alerts
- Added dynamic chat page creation and leave cleanup
- Fixed chapter bounds/state and empty-search handling

**Accepted**:
- Single TCP progress listener with `app.QueueUpdateDraw`
- Server-driven TCP progress flow
- UDP subscribe/unsubscribe and in-app alert handling
- Dynamic discussion room pages with leave cleanup and chapter `0..total_chapters` validation

## Align Remaining TUI Files
**Attached Files**:
- ./cmd/tui/ws-client.go
- ./cmd/tui/api.go
- ./cmd/tui/main.go
- ./cmd/tui/state.go
- ./cmd/tui/tcp-client.go
- ./cmd/tui/udp-client.go
- ./cmd/tui/util.go

**Prompt**: Fix the remaining TUI files to match the updated major TUI components.

**AI Suggestions**:
- Updated session state (`UserID`, `NotificationsView`) and HTTP client headers/error handling
- Added TCP auth handshake and newline framing, plus UDP subscribe/unsubscribe and notification reader
- Wired WebSocket read loop with `app.QueueUpdateDraw` and added the `[Notifications]` screen

**Accepted**:
- Added `UserID` and `NotificationsView` to `State`
- Sent `Authorization: Bearer` + `Content-Type: application/json` in `API`
- Added TCP auth and UDP subscribe/unsubscribe helpers, ran `ReadChatMessages` safely via `app.QueueUpdateDraw`, and added the `[Notifications]` screen

## Update Common Package Models
**Attached Files**:
- ./cmd/common/ws-message.go
- ./cmd/common/library.go
- ./cmd/common/tcp-message.go
- ./cmd/common/udp-message.go

**Prompt**: Fix the `common` package structs and use `manga_title` instead of `manga_id` in UDP messages.

**AI Suggestions**:
- Changed `UDPMessage` to use `MangaTitle string` (`json:"manga_title"`) and `Chapter int`
- Expanded `TCPAuthMessage` with `Type` and `Token`
- Marked optional fields with `omitempty` on `ChatMessage` and `SaveReadingProgressRequest`

**Accepted**:
- Replaced `MangaID` with `MangaTitle` in `UDPMessage`
- Updated `TCPAuthMessage` fields
- Added `omitempty` to optional JSON fields

## Align Backend Endpoints with TUI and Common
**Attached Files**:
- ./cmd/backend/endpoints/util.go
- ./cmd/backend/endpoints/admin.go
- ./cmd/backend/endpoints/auth.go
- ./cmd/backend/endpoints/discussion.go
- ./cmd/backend/endpoints/entry.go
- ./cmd/backend/endpoints/library.go
- ./cmd/backend/endpoints/manga.go
- ./cmd/backend/endpoints/misc.go

**Prompt**: Update backend endpoint handlers to align with the new `common` package and TUI client.

**AI Suggestions**:
- Added multi-type ID extraction, Bearer + `Token` auth middleware with `ctx.Abort()`, `user_id` in login responses, and `401`/`409` status codes
- Added gRPC-to-HTTP error mapping (`404`/`400`/`503`) and consolidated library progress/status validation
- Updated UDP chapter release broadcasts to include `MangaTitle` and added JSON chat message parsing with proper WebSocket close handling

**Accepted**:
- Bearer + `Token` auth middleware and `401`/`409` auth responses
- `404`/`503` gRPC error mapping and consolidated progress/status validation
- `MangaTitle` UDP broadcasts and JSON `ChatMessage` handling in `HandleWS`

## Align UDP SubscriberHub with Broadcast Call
**Attached Files**:
- ./cmd/backend/udp/subscriberhub.go

**Prompt**: Fix the UDP `SubscriberHub` to match the `admin.go` `broadcastUDP` call.

**AI Suggestions**:
- Updated `Broadcast(message []byte)` to use the hub's stored `*net.UDPConn`
- Added `sync.RWMutex` and `addr.String()` map keys to prevent data races and duplicate peers
- Added `Register`/`Unregister` support

**Accepted**:
- `Broadcast(message []byte)` using hub-owned `*net.UDPConn`
- Mutex-protected `addr.String()` client map and `Register`/`Unregister` channels

## Remove Invalid `status.Err()` Check in Manga Handler
**Attached Files**:
- ./cmd/backend/endpoints/manga.go

**Prompt**: Fix the invalid `status.Err()` call and unimplemented comment in `manga.go`.

**AI Suggestions**:
- Removed the non-existent `status.Err()` block
- Kept direct `status.FromError(err)` mapping in `writeCatalogGRPCError`

**Accepted**:
- Removed the invalid `status.Err()` block and kept `status.FromError(err)` error mapping

## Align Backend Entrypoint (`main.go`)
**Attached Files**:
- ./cmd/backend/main.go

**Prompt**: Fix backend `main.go` to match the rest of the backend code.

**AI Suggestions**:
- Passed `udpConn` into `udp.NewSubscriberHub(udpConn)` and `udp.StartUdpServer`
- Moved background hubs out of the authenticated route group
- Removed the obsolete `/api/library/:mangaId/status` route and added default ports

**Accepted**:
- Initialized `SubscriberHub(udpConn)` and `StartUdpServer` outside the route group
- Removed `/api/library/:mangaId/status` and applied default port fallbacks

## Align TCP and UDP Server Implementations
**Attached Files**:
- ./cmd/backend/tcp/sessionhub.go
- ./cmd/backend/tcp/server.go
- ./cmd/backend/udp/server.go

**Prompt**: Fix the TCP and UDP server code to align with the rest of the codebase.

**AI Suggestions**:
- Initialized nested `map[net.Conn]bool` in `SessionHub` and added mutex protection and `BroadcastToOthers` for same-user cross-session sync
- Validated TCP auth handshakes on initial client frame
- Handled UDP `subscribe`/`unsubscribe` datagrams via `Register`/`Unregister`

**Accepted**:
- Initialized inner session maps and added `BroadcastToOthers` with mutex safety
- Enforced TCP auth handshakes
- Processed UDP `subscribe`/`unsubscribe` control messages

## Fix Backend Database and Catalog gRPC Client
**Attached Files**:
- ./cmd/backend/db/db.go
- ./cmd/backend/catalog/client.go

**Prompt**: Check and fix backend database code and backend catalog gRPC client code.

**AI Suggestions**:
- Added sentinel errors, explicit SQL column lists, `defer rows.Close()`, optimistic `version` checks, and SQLite WAL/busy-timeout DSN settings
- Added `nil` client guards and a `2s` default gRPC timeout (configurable via `GRPC_TIMEOUT_MS`)

**Accepted**:
- Explicit SQL columns, sentinel errors, `defer rows.Close()`, optimistic version updates, and SQLite WAL/busy-timeout settings
- `2s` gRPC timeout with `nil` client checks

## Re-align Database Code with Provided Schema
**Attached Files**:
- ./cmd/backend/db/db.go
- ./cmd/backend/schema.sql

**Prompt**: Redo the `db.go` fix to match the provided `schema.sql` and audit the schema.

**AI Suggestions**:
- Pointed out cross-database `ATTACH DATABASE` and foreign-key coupling, missing `CHECK` constraints, and trigger dependency on `manga`
- Updated `db.go` to rely on schema defaults, format `updated_at` in UTC, and support `BACKEND_SCHEMA_PATH`

**Accepted**:
- Relied on schema column defaults, formatted UTC `DATETIME` strings, and supported `BACKEND_SCHEMA_PATH`
- Flagged cross-DB coupling in `schema.sql`

## Fix SQLite Backend Schema
**Attached Files**:
- ./cmd/backend/schema.sql

**Prompt**: Fix the backend database schema.

**AI Suggestions**:
- Removed `ATTACH DATABASE`, cross-database `FOREIGN KEY (manga_id) REFERENCES manga(id)`, and the `check_current_chapter_on_update` trigger
- Added `CHECK` constraints for `status`, `current_chapter >= 0`, and `version >= 1`, `ON DELETE CASCADE`, and an index on `user_id`

**Accepted**:
- Decoupled `backend.db` from `catalog.db` and removed the cross-table trigger
- Added `CHECK` constraints, cascade delete, and index on `user_library(user_id)`

## Switch to Login Page on Popup Confirmation
**Attached Files**: None
**Prompt**: Switch to the login page when OK is pressed on the registration confirmation popup.

**AI Suggestions**:
- Added an optional variadic `onConfirm ...func()` callback to `ShowPopupWidget` that runs after removing the modal and restoring focus
- Passed a `pages.SwitchToPage("page-login")` callback from the registration form

**Accepted**:
- Added an optional `onConfirm ...func()` callback to `ShowPopupWidget` and invoked `pages.SwitchToPage("page-login")` upon confirming the registration popup

## Pagination Navigation in Discover TUI
**Attached Files**:
- ./cmd/tui/discover.go

**Prompt**: Add pagination navigation support to the discover screen.

**AI Suggestions**:
- Added `< Prev`, page indicator, and `Next >` controls in `NewDiscoverPage`
- Reset to page 1 on search submission and replaced the `tview.List` cleanly on each page load

**Accepted**:
- Added `< Prev` / `Next >` pagination controls and page indicator in `NewDiscoverPage`, resetting to page 1 on search and replacing the `tview.List` cleanly per page

## Limit Discover Pages Using Protobuf Total
**Attached Files**:
- ./cmd/catalog/catalog.proto
- ./cmd/tui/discover.go

**Prompt**: Limit how many pages a user can explore in the discover screen using the `total` field from `MangaList` in protobuf.

**AI Suggestions**:
- Computed `totalPages` via ceiling division from `mangaList.GetTotal()` and `pageSize` (minimum 1)
- Displayed `Page X/Y` and clamped `Next >` and `loadPage` within `[1, totalPages]`

**Accepted**:
- Computed `totalPages` from `mangaList.GetTotal()` and `pageSize` (`(total + pageSize - 1) / pageSize`, minimum 1), displayed `Page X/Y`, and clamped navigation to `totalPages`

## Cross-Client Library Reading Status Sync
**Attached Files**:
- ./cmd/tui/library.go
- ./cmd/tui/tcp-client.go
- ./cmd/backend/tcp/sessionhub.go
- ./cmd/backend/tcp/server.go
- ./cmd/backend/endpoints/library.go

**Prompt**: Fix missing library reading status updates on another TUI client of the same user.

**AI Suggestions**:
- Explained that `HandleSaveReadingProgress` did not broadcast a `TCPProgressMessage` via `SessionHub` and `SetCurrentOption` on `statusDropdown` could re-trigger `SetSelectedFunc`
- Recommended broadcasting from `HandleSaveReadingProgress` and guarding against programmatic selection changes

**Accepted**:
- Broadcast a `common.TCPProgressMessage` from `HandleSaveReadingProgress` via `SessionHub` and guarded `statusDropdown` against re-triggering on programmatic updates

## Implement Cross-Session TCP Broadcast and Dropdown Guard
**Attached Files**: None
**Prompt**: Generate code implementing the cross-session TCP update and dropdown guard fixes.

**AI Suggestions**:
- Passed `*tcp.SessionHub` into `StartTcpServer` and `HandleSaveReadingProgress`
- Broadcast `progress_updated` events to the user's sessions and updated `e.Status` before calling `SetCurrentOption` in `listenTCPProgressUpdates`

**Accepted**:
- Passed `*tcp.SessionHub` to `StartTcpServer` and `HandleSaveReadingProgress` to broadcast `progress_updated` events, and guarded `statusDropdown` in `library.go` against re-entrant selection callbacks

## Apply Same Loop Guard to Chapter Updates
**Attached Files**: None
**Prompt**: Apply the same update guard and synchronization handling to chapter updates.

**AI Suggestions**:
- Updated `+` and `-` chapter button handlers to mutate `e.CurrentChapter` before `sendProgressUpdate` (rolling back on error)
- Populated a fallback `broadcastStatus` in `HandleSaveReadingProgress` when status is omitted

**Accepted**:
- Updated `+` and `-` chapter button handlers with optimistic chapter state and error rollback, and included fallback status resolution in `HandleSaveReadingProgress` broadcasts

## Troubleshoot Missing TCP Updates After Login
**Attached Files**:
- ./cmd/backend/endpoints/entry.go
- ./cmd/backend/endpoints/library.go

**Prompt**: Investigate why TCP updates still do not appear, checking whether it relates to starting the TCP client after login or `library.go`.

**AI Suggestions**:
- Pointed out verifying `GetUsernameFromGinContext` against the TCP auth handshake username and ensuring a single shared `SessionHub` instance across `main.go`
- Checked `NewLibraryPage` / `state.TCPConn` lifecycle on login/re-login alongside targeted `log.Printf` checkpoints

**Accepted**:
- Verified username consistency between auth/TCP registration and `SessionHub` wiring, and added diagnostic logging across TCP handshake, HTTP progress broadcast, and TUI receive loops

## Show Max Chapters in Chapter Change Indicator
**Attached Files**:
- ./cmd/backend/endpoints/library.go

**Prompt**: Show max chapters in the chapter change UI element.

**AI Suggestions**:
- Added a `formatChapterIndicator` helper (`<current>/<max>`) in `library.go` and stored `maxChapters` in `libraryRowWidgets`
- Updated the indicator across initial rendering, `+`/`-` clicks, and `listenTCPProgressUpdates`

**Accepted**:
- Formatted chapter indicators as `<current>/<max>` using a helper and `maxChapters` stored in `libraryRowWidgets` across initial render, button actions, and TCP updates

## Missing Notification on Admin New Chapter Release
**Attached Files**:
- ./cmd/backend/endpoints/admin.go
- ./cmd/tui/util.go

**Prompt**: Troubleshoot why no notification appears when an admin triggers a new chapter release even when the TUI is logged in.

**AI Suggestions**:
- Suggested checking `SubscriberHub` connection initialization and `WriteToUDP` broadcasting
- Checked `StartUdpServer` subscription handling on the matching `UDP_PORT`, `common.UDPMessage` JSON tags, and `state.NotificationsView` initialization

**Accepted**:
- Verified `SubscriberHub` connection wiring, `UDP_PORT` alignment, `common.UDPMessage` JSON mapping, and `state.NotificationsView` setup for incoming release events

## Debug Missing Backend Subscription Logs on Login
**Attached Files**:
- ./cmd/tui/udp-client.go
- ./cmd/backend/udp/subscriberhub.go
- ./cmd/backend/main.go

**Prompt**: Share UDP client, `SubscriberHub`, and `main.go` after noticing no subscription log in the backend on login.

**AI Suggestions**:
- Noted `main.go` and `SubscriberHub` wiring looked sound
- Advised verifying `StartUdpServer` reads and registers `"subscribe"` datagrams on the same port/socket, `common.UDPMessage` tags match, and `StartUdpClient` is reached after login/TCP setup

**Accepted**:
- Checked `StartUdpServer` subscription handling, `UDP_PORT` consistency, and login flow execution into `StartUdpClient`

## Inspect UDP Server and Message Definition
**Attached Files**:
- ./cmd/backend/udp/server.go
- ./cmd/common/udp-message.go

**Prompt**: Provide UDP server and `common.UDPMessage` files after confirming no subscribing log appears on login.

**AI Suggestions**:
- Confirmed `StartUdpServer` registers on `"subscribe"` and `common.UDPMessage` matches
- Suggested checking login flow ordering, `UDP_PORT`/`.env` consistency, stale binaries, and adding send/receive logs around `conn.Write` and `conn.ReadFromUDP`

**Accepted**:
- Checked `UDP_PORT`/environment alignment and process/binary state, and logged `conn.Write` and `conn.ReadFromUDP` around UDP subscription traffic

## Resolve `WriteToUDP` Error on Connected UDP Socket
**Attached Files**: None
**Prompt**: Explain why `conn.Write(subPayload)` in `udp-client.go` does not work and why using `WriteToUDP` with `resolvedAddr` causes an error, and provide a solution.

**AI Suggestions**:
- Explained that `net.DialUDP` returns a connected UDP socket where `WriteToUDP` errors (`use of WriteTo with pre-connected UDP`)
- Recommended keeping `DialUDP` with `conn.Write` and logging/returning write errors (or using `net.ListenUDP` if unconnected), and checked login/port prerequisites

**Accepted**:
- Kept `net.DialUDP` with `conn.Write(subPayload)` and logged/handled write errors rather than calling `WriteToUDP` on a connected socket

## Health Check for Backend, Catalog, TCP, and UDP
**Attached Files**:
- ./cmd/backend/endpoints/misc.go

**Prompt**: Add health checks for backend and catalog, including TCP and UDP.

**AI Suggestions**:
- Extended `HandleHealthCheck` to check `catalog.CallPing` plus bounded `net.DialTimeout` probes for TCP and UDP
- Returned individual subsystem statuses (`503` if any check fails) and passed `udpConn` from `main.go`

**Accepted**:
- Extended `HandleHealthCheck` with bounded TCP and UDP connectivity probes alongside the catalog health check and wired `udpConn` in `main.go`