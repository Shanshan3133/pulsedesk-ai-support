CREATE TABLE IF NOT EXISTS tickets (
  id TEXT PRIMARY KEY,
  company TEXT NOT NULL,
  subject TEXT NOT NULL,
  message TEXT NOT NULL,
  channel TEXT NOT NULL DEFAULT 'Email',
  category TEXT NOT NULL CHECK (category IN ('Bug', 'Feature request', 'Billing', 'Technical', 'How-to', 'Other')),
  priority TEXT NOT NULL CHECK (priority IN ('Urgent', 'High', 'Medium', 'Low')),
  sentiment TEXT NOT NULL CHECK (sentiment IN ('Frustrated', 'Negative', 'Neutral', 'Positive')),
  status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'resolved', 'closed')),
  confidence SMALLINT NOT NULL CHECK (confidence BETWEEN 0 AND 100),
  reason TEXT NOT NULL,
  draft TEXT NOT NULL,
  analysis_source TEXT NOT NULL DEFAULT 'heuristic',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS tickets_priority_created_idx ON tickets (priority, created_at DESC);
CREATE INDEX IF NOT EXISTS tickets_category_idx ON tickets (category);
CREATE INDEX IF NOT EXISTS tickets_status_idx ON tickets (status);

INSERT INTO tickets (id, company, subject, message, channel, category, priority, sentiment, status, confidence, reason, draft, analysis_source, created_at, updated_at) VALUES
('TKT-2481', 'Northstar Labs', 'Production API returning 503 errors', 'Our production integration has been returning 503s since 9:12 AM ET. This is blocking order processing for all US customers.', 'Slack', 'Bug', 'Urgent', 'Frustrated', 'open', 96, 'Production outage · Revenue impact · Immediate help requested', E'Hi Maya,\n\nI am sorry for the disruption. We have marked this as urgent and our engineering team is investigating the elevated 503 responses. Could you send one recent request ID so we can trace it end-to-end?\n\nBest,\nAlex', 'seed', NOW() - INTERVAL '4 minutes', NOW() - INTERVAL '4 minutes'),
('TKT-2479', 'Acme Studio', 'SSO configuration help', 'We are trying to connect Okta but the metadata URL is rejected during setup.', 'Email', 'Technical', 'High', 'Neutral', 'open', 78, 'Enterprise authentication blocked · Setup incomplete', E'Hi Jordan,\n\nHappy to help get Okta connected. Please confirm the metadata URL points to your IdP metadata XML and share the exact error message.\n\nBest,\nAlex', 'seed', NOW() - INTERVAL '18 minutes', NOW() - INTERVAL '18 minutes'),
('TKT-2477', 'Vertex Health', 'Invoice shows duplicate charge', 'The August invoice appears to include our platform fee twice.', 'Email', 'Billing', 'High', 'Negative', 'open', 82, 'Potential duplicate charge · Payment pending', E'Hi Priya,\n\nThanks for flagging this. I have asked our billing team to review the duplicate fee before your payment is processed.\n\nBest,\nAlex', 'seed', NOW() - INTERVAL '37 minutes', NOW() - INTERVAL '37 minutes')
ON CONFLICT (id) DO NOTHING;
