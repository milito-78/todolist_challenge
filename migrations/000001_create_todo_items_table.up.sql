CREATE TABLE todo_items (
   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
   description TEXT NOT NULL,
   due_date TIMESTAMPTZ NOT NULL
);