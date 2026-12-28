"use client";

import { FormEvent, useEffect, useMemo, useState } from "react";

type Priority = "Urgent" | "High" | "Medium" | "Low";
type Sentiment = "Frustrated" | "Negative" | "Neutral" | "Positive";
type Ticket = { id: string; company: string; initials: string; title: string; preview: string; category: string; priority: Priority; sentiment: Sentiment; time: string; channel: "Email" | "Slack" | "Chat"; message: string; score: number; reason: string; draft: string; status?: string; analysisSource?: string };
type ApiTicket = { id: string; company: string; subject: string; message: string; channel: string; category: string; priority: Priority; sentiment: Sentiment; status: string; confidence: number; reason: string; draft: string; analysis_source: string; created_at: string };

const apiBaseURL = process.env.NEXT_PUBLIC_API_BASE_URL?.replace(/\/$/, "");

function fromApi(ticket: ApiTicket): Ticket {
  const minutes = Math.max(0, Math.floor((Date.now() - new Date(ticket.created_at).getTime()) / 60000));
  const time = minutes < 1 ? "now" : minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} hr`;
  const channel = (["Email", "Slack", "Chat"].includes(ticket.channel) ? ticket.channel : "Email") as Ticket["channel"];
  return { id: ticket.id, company: ticket.company, initials: ticket.company.split(" ").map((word) => word[0]).join("").slice(0, 2).toUpperCase(), title: ticket.subject, preview: ticket.message, category: ticket.category, priority: ticket.priority, sentiment: ticket.sentiment, time, channel, message: ticket.message, score: ticket.confidence, reason: ticket.reason, draft: ticket.draft, status: ticket.status, analysisSource: ticket.analysis_source };
}

const seedTickets: Ticket[] = [
  { id: "TKT-2481", company: "Northstar Labs", initials: "NL", title: "Production API returning 503 errors", preview: "Our production integration has been down since this morning…", category: "Bug", priority: "Urgent", sentiment: "Frustrated", time: "4 min", channel: "Slack", message: "Hi team — our production integration has been returning 503s since 9:12 AM ET. This is blocking order processing for all of our US customers. We haven't changed anything on our side. Can someone investigate immediately?", score: 96, reason: "Production outage · Revenue impact · Customer explicitly requests immediate help", draft: "Hi Maya,\n\nI'm sorry for the disruption — I understand this is blocking your US order processing. We've marked this as urgent and our engineering team is actively investigating the elevated 503 responses.\n\nI'll share the next update within 30 minutes, even if we don't yet have a full resolution. In the meantime, could you send one recent request ID so we can trace it end-to-end?\n\nBest,\nAlex" },
  { id: "TKT-2479", company: "Acme Studio", initials: "AS", title: "SSO configuration help", preview: "We're trying to connect Okta but the metadata URL…", category: "Technical", priority: "High", sentiment: "Neutral", time: "18 min", channel: "Email", message: "We're trying to connect Okta but the metadata URL is rejected during setup. Can you help us verify the configuration?", score: 78, reason: "Enterprise authentication blocked · Setup incomplete · No production outage", draft: "Hi Jordan,\n\nHappy to help get Okta connected. Please confirm that the metadata URL is publicly accessible and points to the IdP metadata XML. If you share the error message, I can narrow this down further.\n\nBest,\nAlex" },
  { id: "TKT-2477", company: "Vertex Health", initials: "VH", title: "Invoice shows duplicate charge", preview: "The August invoice appears to include our platform fee twice…", category: "Billing", priority: "High", sentiment: "Negative", time: "37 min", channel: "Email", message: "The August invoice appears to include our platform fee twice. Please review this before our finance team processes payment.", score: 82, reason: "Potential duplicate charge · Payment pending · Negative customer sentiment", draft: "Hi Priya,\n\nThanks for flagging this. I've asked our billing team to review the duplicate platform fee before your payment is processed. We'll confirm the corrected total shortly.\n\nBest,\nAlex" },
  { id: "TKT-2472", company: "Orbit Analytics", initials: "OA", title: "Export dashboard as PDF", preview: "It would be useful to share a scheduled PDF with executives…", category: "Feature request", priority: "Medium", sentiment: "Positive", time: "1 hr", channel: "Chat", message: "It would be useful to share a scheduled PDF export of the dashboard with executives who don't log in every day.", score: 54, reason: "Product enhancement · No current workflow blocked · Positive sentiment", draft: "Hi Theo,\n\nThanks for the thoughtful suggestion. I've shared the scheduled PDF export idea with our product team, including the executive reporting use case. We'll keep you posted as we evaluate it.\n\nBest,\nAlex" },
  { id: "TKT-2468", company: "Lumen Works", initials: "LW", title: "How do I invite a contractor?", preview: "Can contractors be limited to one workspace only?", category: "How-to", priority: "Low", sentiment: "Neutral", time: "2 hr", channel: "Chat", message: "Can contractors be limited to one workspace only? I don't want them to see our other client projects.", score: 28, reason: "Standard product question · Documentation available · No urgency signals", draft: "Hi Sam,\n\nYes — invite the contractor as a workspace guest and select only the workspace they need. They won't be able to access your other client projects.\n\nBest,\nAlex" },
];

const filters = ["All", "Urgent", "Bug", "Billing", "Feature request"];

export default function Home() {
  const [tickets, setTickets] = useState(seedTickets);
  const [selectedId, setSelectedId] = useState(seedTickets[0].id);
  const [filter, setFilter] = useState("All");
  const [query, setQuery] = useState("");
  const [composerOpen, setComposerOpen] = useState(false);
  const [draft, setDraft] = useState(seedTickets[0].draft);

  const [analyzing, setAnalyzing] = useState(false);
  const [apiMode, setApiMode] = useState<"connecting" | "live" | "demo">(apiBaseURL ? "connecting" : "demo");
  const [apiError, setApiError] = useState("");
  const visibleTickets = useMemo(() => tickets.filter((ticket) => (filter === "All" || ticket.priority === filter || ticket.category === filter) && `${ticket.title} ${ticket.company} ${ticket.id}`.toLowerCase().includes(query.toLowerCase())), [filter, query, tickets]);
  const selected = tickets.find((ticket) => ticket.id === selectedId) ?? tickets[0];
  const sent = selected.status === "resolved";

  useEffect(() => {
    if (!apiBaseURL) return;
    const controller = new AbortController();
    fetch(`${apiBaseURL}/tickets`, { signal: controller.signal })
      .then(async (response) => {
        if (!response.ok) throw new Error("Go API is unavailable");
        return response.json() as Promise<{ tickets: ApiTicket[] }>;
      })
      .then(({ tickets: apiTickets }) => {
        setApiMode("live"); setApiError("");
        if (apiTickets.length === 0) return;
        const next = apiTickets.map(fromApi);
        setTickets(next); setSelectedId(next[0].id); setDraft(next[0].draft);
      })
      .catch((error: Error) => {
        if (error.name !== "AbortError") { setApiMode("demo"); setApiError("Backend unavailable — showing demo data."); }
      });
    return () => controller.abort();
  }, []);

  function selectTicket(ticket: Ticket) { setSelectedId(ticket.id); setDraft(ticket.draft); }
  async function submitTicket(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const subject = String(data.get("subject") || "New customer request");
    const message = String(data.get("message") || "");
    const company = String(data.get("company") || "New customer");
    setAnalyzing(true);
    setApiError("");
    if (apiBaseURL) {
      try {
        const response = await fetch(`${apiBaseURL}/tickets`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ company, subject, message, channel: "Email" }) });
        if (!response.ok) { const body = await response.json().catch(() => ({})) as { error?: string }; throw new Error(body.error || "Could not create ticket"); }
        const newTicket = fromApi(await response.json() as ApiTicket);
        setTickets((current) => [newTicket, ...current]); selectTicket(newTicket); setQuery(""); setFilter("All"); setComposerOpen(false); setAnalyzing(false); setApiMode("live");
        return;
      } catch (error) {
        setApiError(error instanceof Error ? error.message : "Could not reach the Go API"); setAnalyzing(false); return;
      }
    }
    window.setTimeout(() => {
      const lower = `${subject} ${message}`.toLowerCase();
      const isBilling = lower.includes("invoice") || lower.includes("charge") || lower.includes("billing");
      const isBug = lower.includes("error") || lower.includes("broken") || lower.includes("down");
      const urgent = lower.includes("urgent") || lower.includes("production") || lower.includes("down");
      const category = isBilling ? "Billing" : isBug ? "Bug" : "How-to";
      const priority: Priority = urgent ? "Urgent" : isBilling || isBug ? "High" : "Medium";
      const newTicket: Ticket = { id: `TKT-${2482 + tickets.length}`, company, initials: company.split(" ").map((word) => word[0]).join("").slice(0, 2).toUpperCase(), title: subject, preview: message, category, priority, sentiment: urgent ? "Frustrated" : "Neutral", time: "now", channel: "Email", message, score: urgent ? 94 : 68, reason: urgent ? "Urgent language · Possible production impact · Immediate response recommended" : "New inbound request · Response recommended today", draft: `Hi there,\n\nThanks for reaching out about “${subject}.” I've reviewed the details and routed this to the right team. We'll follow up with a concrete next step shortly.\n\nBest,\nAlex`, status: "open", analysisSource: "browser-demo" };
      setTickets((current) => [newTicket, ...current]); selectTicket(newTicket); setQuery(""); setFilter("All"); setComposerOpen(false); setAnalyzing(false);
    }, 900);
  }

  async function sendReply() {
    if (apiBaseURL && apiMode === "live") {
      try {
        const response = await fetch(`${apiBaseURL}/tickets/${encodeURIComponent(selected.id)}`, { method: "PATCH", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ status: "resolved", draft }) });
        if (!response.ok) throw new Error("Could not update ticket");
        const updated = fromApi(await response.json() as ApiTicket);
        setTickets((current) => current.map((ticket) => ticket.id === updated.id ? updated : ticket)); setApiError("");
      } catch (error) { setApiError(error instanceof Error ? error.message : "Could not update ticket"); }
      return;
    }
    setTickets((current) => current.map((ticket) => ticket.id === selected.id ? { ...ticket, status: "resolved", draft } : ticket));
  }

  return (
    <main className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">P</span><span>PulseDesk</span></div>
        <nav aria-label="Main navigation">
          <button className="nav-item active"><span>⌁</span> Inbox <b>{tickets.length}</b></button>
          <button className="nav-item"><span>◫</span> Analytics</button><button className="nav-item"><span>◎</span> Knowledge</button><button className="nav-item"><span>⚙</span> Settings</button>
        </nav>
        <div className="sidebar-bottom"><div className={`ai-status mode-${apiMode}`}><span className="pulse" /><div><strong>{apiMode === "live" ? "Go API connected" : apiMode === "connecting" ? "Connecting backend" : "Demo mode active"}</strong><small>{apiMode === "live" ? "Postgres + AI service" : "Local sample data"}</small></div></div><div className="agent"><span className="avatar avatar-agent">AM</span><div><strong>Alex Morgan</strong><small>Support lead</small></div><span>···</span></div></div>
      </aside>
      <section className="workspace">
        <header className="topbar"><div><p className="eyebrow">SUPPORT OPERATIONS</p><h1>Good morning, Alex</h1></div><div className="top-actions"><button className="icon-button" aria-label="Notifications">♢<i /></button><button className="primary-button" onClick={() => setComposerOpen(true)}>＋ New ticket</button></div></header>
        <section className="metrics" aria-label="Queue metrics">
          <article><div className="metric-label"><span>Open tickets</span><em className="trend down">↓ 8%</em></div><strong>{tickets.length + 18}</strong><div className="mini-bars"><i /><i /><i /><i /><i /><i /></div></article>
          <article><div className="metric-label"><span>Urgent</span><em className="trend up">↑ 2</em></div><strong>{tickets.filter((t) => t.priority === "Urgent").length}</strong><p>Needs attention now</p></article>
          <article><div className="metric-label"><span>Avg. first response</span><em className="trend down">↓ 18%</em></div><strong>8m 42s</strong><p>Target: under 15 min</p></article>
          <article className="ai-card"><div className="metric-label"><span>AI resolution assist</span><em>THIS WEEK</em></div><strong>68%</strong><div className="progress"><i style={{ width: "68%" }} /></div><p>32 drafts accepted</p></article>
        </section>
        <section className="inbox-grid">
          <div className="queue-panel">
            <div className="queue-heading"><div><h2>Priority inbox</h2><span>{visibleTickets.length} tickets</span></div><label className="search">⌕<input aria-label="Search tickets" placeholder="Search" value={query} onChange={(e) => setQuery(e.target.value)} /></label></div>
            <div className="filter-row">{filters.map((item) => <button key={item} className={filter === item ? "selected" : ""} onClick={() => setFilter(item)}>{item}{item === "Urgent" && <span>{tickets.filter((t) => t.priority === "Urgent").length}</span>}</button>)}</div>
            <div className="ticket-list">
              {visibleTickets.map((ticket) => <button key={ticket.id} className={`ticket-row ${selected.id === ticket.id ? "active" : ""}`} onClick={() => selectTicket(ticket)}><span className={`avatar avatar-${ticket.initials.toLowerCase()}`}>{ticket.initials}</span><span className="ticket-copy"><span className="ticket-line"><strong>{ticket.title}</strong><time>{ticket.time}</time></span><span className="company-line">{ticket.company} · {ticket.channel}</span><span className="preview">{ticket.preview}</span><span className="tags"><em className={`priority priority-${ticket.priority.toLowerCase()}`}>{ticket.priority}</em><em>{ticket.category}</em><em className={`sentiment sentiment-${ticket.sentiment.toLowerCase()}`}>{ticket.sentiment}</em></span></span></button>)}
              {visibleTickets.length === 0 && <div className="empty-state"><strong>No tickets found</strong><span>Try a different filter or search term.</span></div>}
            </div>
          </div>
          <article className="detail-panel">
            <header className="detail-header"><div><span className={`priority priority-${selected.priority.toLowerCase()}`}>{selected.priority}</span><span>{selected.id}</span></div><button aria-label="More actions">···</button></header>
            <div className="detail-scroll"><h2>{selected.title}</h2><div className="requester"><span className={`avatar avatar-${selected.initials.toLowerCase()}`}>{selected.initials}</span><div><strong>{selected.company}</strong><span>Customer · via {selected.channel}</span></div><time>{selected.time} ago</time></div><div className="message"><p>{selected.message}</p></div>
              <section className="ai-analysis"><div className="ai-title"><span className="spark">✦</span><strong>AI analysis</strong><em>{selected.score}% confidence</em></div><div className="analysis-grid"><div><span>Category</span><strong>{selected.category}</strong></div><div><span>Sentiment</span><strong>{selected.sentiment}</strong></div><div><span>Priority</span><strong>{selected.priority}</strong></div></div><p><span>Why</span>{selected.reason}</p></section>
              <section className="reply-box"><div className="reply-title"><div><span className="spark">✦</span><strong>Suggested reply</strong><em>{selected.analysisSource === "claude" ? "Claude generated" : "AI generated"}</em></div><button onClick={() => setDraft(selected.draft)}>↻ Regenerate</button></div><textarea aria-label="Suggested reply draft" value={draft} onChange={(e) => setDraft(e.target.value)} /><div className="reply-footer"><span>AI can make mistakes. Review before sending.</span><button className={sent ? "sent" : ""} onClick={sendReply}>{sent ? "✓ Resolved" : "Send reply  ↗"}</button></div></section>
              {apiError && <p className="api-error" role="status">{apiError}</p>}
            </div>
          </article>
        </section>
      </section>
      {composerOpen && <div className="modal-backdrop" onMouseDown={(e) => e.target === e.currentTarget && setComposerOpen(false)}><form className="modal" onSubmit={submitTicket}><div className="modal-head"><div><span className="spark">✦</span><div><h2>Create test ticket</h2><p>{apiMode === "live" ? "The Go backend will save and analyze it." : "AI will classify and prioritize it automatically."}</p></div></div><button type="button" onClick={() => setComposerOpen(false)}>×</button></div><label>Company<input name="company" required placeholder="e.g. Atlas Cloud" /></label><label>Subject<input name="subject" required placeholder="What does the customer need?" /></label><label>Customer message<textarea name="message" required placeholder="Paste an inbound support request…" /></label>{apiError && <p className="form-error" role="alert">{apiError}</p>}<div className="modal-actions"><button type="button" onClick={() => setComposerOpen(false)}>Cancel</button><button className="primary-button" disabled={analyzing}>{analyzing ? "✦ Analyzing…" : "Create & analyze"}</button></div></form></div>}
    </main>
  );
}
