ALTER TABLE journal_entries DROP CONSTRAINT journal_entries_entry_type_check;
ALTER TABLE journal_entries ADD CONSTRAINT journal_entries_entry_type_check
  CHECK (entry_type IN ('free', 'daily', 'gratitude', 'reflection', 'lesson', 'experience', 'observation', 'stoic'));
CREATE INDEX journal_entries_stoic_idx ON journal_entries (day) WHERE entry_type = 'stoic';
