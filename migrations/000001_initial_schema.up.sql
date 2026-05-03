-- Job definitions
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    image TEXT NOT NULL,
    credentials JSONB,        -- references only, never actual secrets
    env_vars JSONB,
    schedule TEXT,            -- cron expression, nullable = manual only
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- Individual execution runs
CREATE TABLE runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID REFERENCES jobs(id),
    status TEXT NOT NULL,     -- pending, running, succeeded, failed
    triggered_by TEXT,        -- manual, scheduler
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    exit_code INT,
    pod_name TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Failure reports
CREATE TABLE failure_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID REFERENCES runs(id),
    technical_summary TEXT,   -- stack trace, exact error, line number
    plain_summary TEXT,       -- human readable: what failed, why, what to do
    failed_at_line INT,
    error_type TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- Log storage (for completed runs)
CREATE TABLE run_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID REFERENCES runs(id),
    content TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);
