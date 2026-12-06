-- Daily request counts per route, to see which pages and actions get used.
-- No URLs, IPs or individual hits are kept.
CREATE TABLE page_usage (
    day     DATE    NOT NULL DEFAULT CURRENT_DATE,
    method  TEXT    NOT NULL,          -- GET = page view, POST = action
    pattern TEXT    NOT NULL,          -- route pattern, e.g. /drones/{id}
    device  TEXT    NOT NULL CHECK (device IN ('mobile','desktop')),
    count   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (day, method, pattern, device)
);
