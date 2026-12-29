package dashboard

import (
	"html/template"
	"net/http"

	"github.com/phpDocumentor/pull-request-monitor/internal/monitor"
)

type Server struct {
	monitor  *monitor.Monitor
	template *template.Template
}

func New(monitor *monitor.Monitor) *Server {
	return &Server{
		monitor:  monitor,
		template: template.Must(template.New("dashboard").Parse(page)),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.index)
	mux.HandleFunc("GET /healthz", s.health)
	return mux
}

func (s *Server) index(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	repositories := s.monitor.Overview()
	data := struct {
		Repositories []monitor.RepositoryOverview
		TotalPRs     int
		DraftPRs     int
	}{Repositories: repositories}
	for _, repository := range repositories {
		data.TotalPRs += len(repository.PullRequests)
		for _, pullRequest := range repository.PullRequests {
			if pullRequest.Draft {
				data.DraftPRs++
			}
		}
	}
	if err := s.template.Execute(response, struct {
		Repositories []monitor.RepositoryOverview
		TotalPRs     int
		DraftPRs     int
	}{Repositories: data.Repositories, TotalPRs: data.TotalPRs, DraftPRs: data.DraftPRs}); err != nil {
		http.Error(response, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) health(response http.ResponseWriter, _ *http.Request) {
	response.WriteHeader(http.StatusOK)
	_, _ = response.Write([]byte("ok\n"))
}

const page = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta http-equiv="refresh" content="60">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Pull request monitor</title>
  <style>
    :root {
      color-scheme: light dark;
      --background: #f4f7fb;
      --surface: #fff;
      --surface-muted: #eef2f8;
      --text: #172033;
      --muted: #667085;
      --border: #dce3ee;
      --accent: #5b5bd6;
      --accent-soft: #e8e8ff;
      --success: #13795b;
      --success-soft: #dff7ed;
      --warning: #946200;
      --warning-soft: #fff1c7;
      font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    }
    @media (prefers-color-scheme: dark) {
      :root {
        --background: #101522;
        --surface: #192132;
        --surface-muted: #222c40;
        --text: #edf2ff;
        --muted: #aeb8cc;
        --border: #344057;
        --accent: #a7a5ff;
        --accent-soft: #30305f;
        --success: #67d9b0;
        --success-soft: #173f35;
        --warning: #ffd36a;
        --warning-soft: #493a16;
      }
    }
    * { box-sizing: border-box; }
    body { background: var(--background); color: var(--text); margin: 0; min-height: 100vh; }
    .shell { margin: 0 auto; max-width: 1280px; padding: 2.5rem 1.25rem 4rem; }
    .hero { align-items: flex-end; display: flex; justify-content: space-between; gap: 1rem; margin-bottom: 2rem; }
    h1 { font-size: clamp(1.8rem, 4vw, 2.6rem); letter-spacing: -.04em; margin: 0; }
    .subtitle { color: var(--muted); margin: .5rem 0 0; }
    .refresh { color: var(--muted); font-size: .85rem; white-space: nowrap; }
    .summary { display: grid; gap: 1rem; grid-template-columns: repeat(3, 1fr); margin-bottom: 2rem; }
    .summary-card, .repository { background: var(--surface); border: 1px solid var(--border); border-radius: 1rem; box-shadow: 0 8px 25px #18213d0d; }
    .summary-card { padding: 1.15rem 1.25rem; }
    .summary-label { color: var(--muted); font-size: .8rem; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; }
    .summary-value { display: block; font-size: 2rem; font-weight: 750; margin-top: .35rem; }
    .repository { margin-bottom: 1.25rem; overflow: hidden; }
    .repository-header { align-items: center; background: linear-gradient(120deg, var(--surface), var(--surface-muted)); display: flex; justify-content: space-between; gap: 1rem; padding: 1.1rem 1.25rem; }
    h2 { font-size: 1.05rem; margin: 0; }
    .count { background: var(--accent-soft); border-radius: 999px; color: var(--accent); font-size: .8rem; font-weight: 750; padding: .3rem .65rem; }
    .table-wrap { overflow-x: auto; }
    table { border-collapse: collapse; min-width: 720px; width: 100%; }
    th, td { border-top: 1px solid var(--border); padding: .85rem 1.25rem; text-align: left; vertical-align: middle; }
    th { color: var(--muted); font-size: .72rem; letter-spacing: .08em; text-transform: uppercase; }
    td { font-size: .92rem; }
    a { color: var(--accent); font-weight: 700; text-decoration: none; }
    a:hover { text-decoration: underline; }
    .title { color: var(--text); font-weight: 600; max-width: 440px; }
    .author { color: var(--muted); }
    .branches { color: var(--muted); font-size: .82rem; white-space: nowrap; }
    .branch { display: inline-block; max-width: 150px; overflow: hidden; text-overflow: ellipsis; vertical-align: bottom; }
    code { background: var(--surface-muted); border-radius: .35rem; color: var(--text); padding: .2rem .35rem; }
    .badge { border-radius: 999px; display: inline-block; font-size: .76rem; font-weight: 750; padding: .3rem .6rem; }
    .badge-open { background: var(--success-soft); color: var(--success); }
    .badge-draft { background: var(--warning-soft); color: var(--warning); }
    .badge-passing { background: var(--success-soft); color: var(--success); }
    .badge-failing { background: #ef44441a; color: #dc2626; }
    .badge-pending { background: var(--warning-soft); color: var(--warning); }
    .badge-none, .badge-unknown { background: var(--surface-muted); color: var(--muted); }
    .empty, .error { margin: 0; padding: 1.25rem; }
    .empty { color: var(--muted); }
    .error { background: #ef44441a; color: #dc2626; }
    @media (max-width: 680px) {
      .shell { padding-top: 1.5rem; }
      .hero { align-items: flex-start; flex-direction: column; }
      .summary { grid-template-columns: 1fr; }
      .refresh { white-space: normal; }
    }
  </style>
</head>
<body>
<main class="shell">
  <header class="hero">
    <div><h1>Pull request monitor</h1><p class="subtitle">A quick overview of your Dependabot pull requests.</p></div>
    <div class="refresh">Auto-refreshes every 60 seconds</div>
  </header>
  <section class="summary" aria-label="Summary">
    <div class="summary-card"><span class="summary-label">Repositories</span><strong class="summary-value">{{len .Repositories}}</strong></div>
    <div class="summary-card"><span class="summary-label">Dependabot PRs</span><strong class="summary-value">{{.TotalPRs}}</strong></div>
    <div class="summary-card"><span class="summary-label">Draft pull requests</span><strong class="summary-value">{{.DraftPRs}}</strong></div>
  </section>
  {{range .Repositories}}
    <section class="repository">
      <header class="repository-header"><h2>{{.Name}}</h2><span class="count">{{len .PullRequests}} Dependabot</span></header>
    {{if .Error}}<p class="error" role="alert">Unable to load this repository: {{.Error}}</p>{{else if .PullRequests}}
      <div class="table-wrap"><table>
        <thead><tr><th>PR</th><th>Title</th><th>Author</th><th>Branches</th><th>Checks</th><th>Status</th></tr></thead>
        <tbody>
        {{range .PullRequests}}
          <tr>
            <td><a href="{{.HTMLURL}}">#{{.Number}}</a></td>
            <td class="title">{{.Title}}</td>
            <td class="author">{{.Author}}</td>
            <td class="branches"><code class="branch" title="{{.Head}}">{{.Head}}</code> → <code class="branch" title="{{.Base}}">{{.Base}}</code></td>
            <td>{{if eq .Checks "passing"}}<span class="badge badge-passing">Passing</span>{{else if eq .Checks "failing"}}<span class="badge badge-failing">Failing</span>{{else if eq .Checks "pending"}}<span class="badge badge-pending">Pending</span>{{else if eq .Checks "none"}}<span class="badge badge-none">No checks</span>{{else}}<span class="badge badge-unknown">Unknown</span>{{end}}</td>
            <td>{{if .Draft}}<span class="badge badge-draft">Draft</span>{{else}}<span class="badge badge-open">Open</span>{{end}}</td>
          </tr>
        {{end}}
        </tbody>
      </table></div>
    {{else}}<p class="empty">No open pull requests.</p>{{end}}
    </section>
  {{end}}
</main>
</body>
</html>`
