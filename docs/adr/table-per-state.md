# One table per state

## Decision

Each state has its own table: `backlog`, `focus` and `done`. Moving a task deletes its row from one table and creates it in the next, in one transaction. The task keeps its ID, a ULID, and its `created_at`.

## Why

Each table has only the columns its state needs, and all of them are `NOT NULL`. A row that makes no sense, such as a backlog task with a completion time, cannot be stored.

Each state is also its own Go type, so the compiler rejects a move that does not exist, such as completing a task straight from the backlog.

## Rejected

**One `tasks` table with a `status` column.** This was the earlier design. `promoted_at` and `completed_at` had to be nullable, so the database could hold impossible rows. The rules for moving a task were spread over the commands as column names in strings.

**Integer IDs.** A number from one table means nothing in the next. With a ULID, a command that waits for an editor or a confirmation still finds the same task after it has moved.

## Consequences

- A new state means a new table, a new type and new moves
- Reading all open tasks takes two queries. `openTasks` is the one place that does it, so a number means the same task in every command
- Demoting a task drops its `promoted_at` and `position`, and completing it does too
