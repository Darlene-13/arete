CREATE VIEW chronicle AS
  SELECT e.user_id, j.day, 'journal' AS source, e.id AS ref FROM journal_entries j JOIN entities e USING (id) WHERE e.deleted_at IS NULL
  UNION ALL SELECT e.user_id, v.day, 'event', e.id FROM events v JOIN entities e USING (id) WHERE e.deleted_at IS NULL
  UNION ALL SELECT t.user_id, ((t.completed_at AT TIME ZONE u.timezone) - make_interval(hours => u.day_starts_at))::date, 'task', t.id
            FROM tasks t JOIN users u ON u.id = t.user_id WHERE t.completed_at IS NOT NULL
  UNION ALL SELECT h.user_id, he.day, 'habit', h.id FROM habit_entries he JOIN habits h ON h.id = he.habit_id
  UNION ALL SELECT e.user_id, r.day, 'reading', r.id FROM reading_sessions r JOIN entities e ON e.id = r.book_id WHERE e.deleted_at IS NULL
  UNION ALL SELECT e.user_id, s.day, 'study', s.id FROM study_sessions s JOIN entities e ON e.id = s.topic_id WHERE e.deleted_at IS NULL;
