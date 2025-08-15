-- Сначала удалим дубликаты, если они есть.
-- Эта сложная команда оставит только одну, самую новую запись для каждого алиаса.
DELETE FROM urls
WHERE ctid IN (
  SELECT ctid FROM (
    SELECT ctid, ROW_NUMBER() OVER (PARTITION BY alias ORDER BY created_at DESC) as rn
    FROM urls
  ) t WHERE t.rn > 1
);

-- А теперь добавляем ограничение.
ALTER TABLE urls ADD CONSTRAINT urls_alias_unique UNIQUE (alias);