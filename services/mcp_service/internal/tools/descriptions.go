package tools

type OperationDescription struct {
	Summary     string
	Description string
}

var Operations = map[string]OperationDescription{
	"get_web_page": {
		Summary:     "Get web page",
		Description: `Fetches a public web page in a real Chrome browser, extracts the main readable content, converts it to Markdown, and returns the text. Use for reading articles, documentation, blog posts, and JavaScript-rendered pages. Requires a valid absolute URL. Optional timeout controls the maximum page load/extraction time. Does not interact with forms, perform login, click links, download files, or return raw HTML. For pages that need scrolling, multiple steps, or staying open across calls (infinite scroll, websocket feeds), use open_page instead.`,
	},
	"open_page": {
		Summary:     "Open a live web page",
		Description: `Opens a URL in a real Chrome tab and KEEPS IT OPEN, returning a session_id you reuse in scroll_page, read_page, act_page and finally close_page. Use this (not get_web_page) for pages requiring scrolling (e.g. LinkedIn infinite scroll), live/websocket-updated content, login, or any multi-step interaction. Requires a valid absolute URL. Optional wait_selector waits for a CSS selector to become visible before returning; optional timeout bounds load time. ALWAYS call close_page when finished; idle tabs are auto-closed after a timeout.`,
	},
	"scroll_page": {
		Summary:     "Scroll a live web page",
		Description: `Scrolls an open page (from open_page) to the bottom 'times' times with a 'delay_ms' pause between scrolls, to trigger lazy-loading / infinite scroll. Defaults: times=3, delay_ms=800. Returns the resulting document scroll height. Requires session_id. Follow with read_page to get the newly loaded content.`,
	},
	"read_page": {
		Summary:     "Read a live web page",
		Description: `Extracts the CURRENT DOM of an open page (from open_page) — reflecting any scrolling or interaction already performed. Requires session_id. Optional format: "markdown" (default; readable main content), "text" (visible innerText), or "html" (raw outerHTML). Does not navigate or close the page.`,
	},
	"act_page": {
		Summary:     "Interact with a live web page",
		Description: `Interacts with an open page (from open_page). Requires session_id plus at least one of: click (CSS selector to click), wait_selector (CSS selector to wait until visible), eval (raw JavaScript to evaluate, result returned as JSON), sleep_ms (pause after acting). Use for clicking "show more", expanding sections, or running custom JS. Follow with read_page to capture results.`,
	},
	"close_page": {
		Summary:     "Close a live web page",
		Description: `Closes an open page (from open_page) and frees its browser tab. Requires session_id. Always call this when finished with a page opened by open_page.`,
	},
	"list_pages": {
		Summary:     "List open live web pages",
		Description: `Lists the currently open page sessions (from open_page) with their id, url, and timestamps. Use to recover a session_id or check what is still open.`,
	},
}
