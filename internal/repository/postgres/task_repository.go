package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, created_at, updated_at,
		                   recurrence_type, recurrence_interval, recurrence_day_of_month,
		                   recurrence_specific_dates, is_recurring_task)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, title, description, status, created_at, updated_at,
		          recurrence_type, recurrence_interval, recurrence_day_of_month,
		          recurrence_specific_dates, is_recurring_task
	`

	recurrenceType, recurrenceInterval, dayOfMonth, specificDates := flattenRecurrence(task.Recurrence)

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.CreatedAt, task.UpdatedAt,
		recurrenceType, recurrenceInterval, dayOfMonth, specificDates, task.IsRecurringTask,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at,
		       recurrence_type, recurrence_interval, recurrence_day_of_month,
		       recurrence_specific_dates, is_recurring_task
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4,
			recurrence_type = $5,
			recurrence_interval = $6,
			recurrence_day_of_month = $7,
			recurrence_specific_dates = $8,
			is_recurring_task = $9
		WHERE id = $10
		RETURNING id, title, description, status, created_at, updated_at,
		          recurrence_type, recurrence_interval, recurrence_day_of_month,
		          recurrence_specific_dates, is_recurring_task
	`

	recurrenceType, recurrenceInterval, dayOfMonth, specificDates := flattenRecurrence(task.Recurrence)

	row := r.pool.QueryRow(ctx, query,
		task.Title, task.Description, task.Status, task.UpdatedAt,
		recurrenceType, recurrenceInterval, dayOfMonth, specificDates, task.IsRecurringTask,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at,
		       recurrence_type, recurrence_interval, recurrence_day_of_month,
		       recurrence_specific_dates, is_recurring_task
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task           		taskdomain.Task
		status         		string
		recurrenceType 		sql.NullString
		recurrenceInterval 	sql.NullInt64
		dayOfMonth     		sql.NullInt64
		specificDates  		[]string
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.CreatedAt,
		&task.UpdatedAt,
		&recurrenceType,
		&recurrenceInterval,
		&dayOfMonth,
		&specificDates,
		&task.IsRecurringTask,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	if recurrenceType.Valid {
		rs := taskdomain.RecurrenceSettings{
			Type: taskdomain.RecurrenceType(recurrenceType.String),
		}
		if recurrenceInterval.Valid {
			rs.Interval = int(recurrenceInterval.Int64)
		}
		if dayOfMonth.Valid {
			rs.DayOfMonth = int(dayOfMonth.Int64)
		}
		if len(specificDates) > 0 {
			rs.SpecificDates = specificDates
		}
		task.Recurrence = &rs
	}

	return &task, nil
}

// разбивает RecurrenceSettings на отдельные значения для SQL-запроса.
func flattenRecurrence(rs *taskdomain.RecurrenceSettings) (recurrenceType string, recurrenceInterval, dayOfMonth *int, specificDates []string) {
	if rs == nil {
		return "", nil, nil, nil
	}

	recurrenceType = string(rs.Type)

	switch rs.Type {
	case taskdomain.RecurrenceDaily:
		if rs.Interval > 0 {
			recurrenceInterval = &rs.Interval
		}
	case taskdomain.RecurrenceMonthly:
		if rs.DayOfMonth > 0 {
			dayOfMonth = &rs.DayOfMonth
		}
	case taskdomain.RecurrenceSpecificDates:
		if len(rs.SpecificDates) > 0 {
			specificDates = rs.SpecificDates
		}
	case taskdomain.RecurrenceEvenDays, taskdomain.RecurrenceOddDays:
	}

	return recurrenceType, recurrenceInterval, dayOfMonth, specificDates
}
