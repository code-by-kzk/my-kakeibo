CREATE TABLE settlement_period_settings (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    start_month date NOT NULL CHECK (extract(day FROM start_month) = 1)
);

-- 旧精算に対象月がないため、最後の精算月までをひとまとめにする。
INSERT INTO settlement_period_settings (start_month)
SELECT COALESCE(
    date_trunc('month', (SELECT max(date) FROM settlements)::timestamp) + interval '1 month',
    date_trunc('month', (SELECT min(date) FROM expenses)::timestamp),
    date_trunc('month', now() AT TIME ZONE 'Asia/Tokyo')
)::date;

ALTER TABLE settlements ADD COLUMN target_month date
    CHECK (extract(day FROM target_month) = 1 AND target_month <= date);

CREATE INDEX idx_settlements_target_month ON settlements (target_month, date);
