CREATE TABLE IF NOT EXISTS build_reports (
    id TEXT PRIMARY KEY NOT NULL,
    submission_id TEXT NOT NULL UNIQUE,
    assignment_id TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('PASSED', 'FAILED')),
    success BOOLEAN NOT NULL CHECK (success = (status = 'PASSED')),
    checks TEXT NOT NULL,
    analyzed_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS reports_by_assignment
    ON build_reports (assignment_id, analyzed_at, id);
