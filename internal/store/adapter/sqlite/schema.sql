CREATE TABLE IF NOT EXISTS artifacts (
    id TEXT PRIMARY KEY NOT NULL,
    original_name TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK (size_bytes >= 0),
    created_at DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS submissions (
    id TEXT PRIMARY KEY NOT NULL,
    student_id TEXT NOT NULL,
    assignment_id TEXT NOT NULL,
    artifact_id TEXT NOT NULL UNIQUE REFERENCES artifacts(id),
    submitted_at DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS submissions_by_assignment
    ON submissions (assignment_id, submitted_at, id);
