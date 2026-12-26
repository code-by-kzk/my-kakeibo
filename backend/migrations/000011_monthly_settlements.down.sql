-- 対象月の情報が失われる場合はロールバックを拒否する。
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM settlements WHERE target_month IS NOT NULL) THEN
        RAISE EXCEPTION 'Monthly settlements exist';
    END IF;
END $$;

ALTER TABLE settlements DROP COLUMN target_month;
DROP TABLE settlement_period_settings;
