package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/milito-78/todolist_challenge/domains"
	"github.com/milito-78/todolist_challenge/errors"
	"github.com/milito-78/todolist_challenge/pkg"
	"github.com/milito-78/todolist_challenge/repositories/repository_contracts"
)

type TodoItemRepository struct {
	db    *sql.DB
	table string
}

func NewTodoItemRepository(db *sql.DB) repository_contracts.TodoItemRepository {
	return &TodoItemRepository{db: db, table: "todo_items"}
}

func (t *TodoItemRepository) Create(ctx context.Context, item *domains.TodoItem) (created *domains.TodoItem, err error) {
	logger := pkg.GetLoggerFromContext(ctx).With("scope", "TodoItemRepository@Create")
	err = squirrel.
		Insert(t.table).
		Columns("description", "due_date").
		Values(item.Description, item.DueDate).
		Suffix("RETURNING id").
		PlaceholderFormat(squirrel.Dollar).
		RunWith(t.db).
		QueryRowContext(ctx).
		Scan(&item.ID)
	if err != nil {
		logger.Error("error during create item", "err", err, "item", item)
		return nil, err
	}
	return item, nil
}

func (t *TodoItemRepository) Update(ctx context.Context, item *domains.TodoItem) (err error) {
	var (
		affected int64
		row      sql.Result
		logger   = pkg.GetLoggerFromContext(ctx).With("scope", "TodoItemRepository@Update", "item", item)
	)

	row, err = squirrel.Update(t.table).
		Set("description", item.Description).
		Set("due_date", item.DueDate).
		Where(squirrel.Eq{"id": item.ID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(t.db).
		ExecContext(ctx)

	if err != nil {
		logger.Error("Error updating todo item", "err", err)
		return errors.NewInternalError(err)
	}

	if affected, err = row.RowsAffected(); err != nil {
		logger.Error("Error updating todo item (RowsAffected)", "err", err)
		return errors.NewInternalError(err)
	} else if affected <= 0 {
		logger.Error("Error updating todo item (No Rows Affected)", "err", err)
		return errors.NewInternalError(fmt.Errorf("no rows affected"))
	}

	return nil
}

func (t *TodoItemRepository) Delete(ctx context.Context, ID string) (err error) {
	var (
		affected int64
		row      sql.Result
		logger   = pkg.GetLoggerFromContext(ctx).With("scope", "TodoItemRepository@Delete", "ID", ID)
	)

	row, err = squirrel.
		Delete(t.table).
		Where(squirrel.Eq{"id": ID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(t.db).
		ExecContext(ctx)

	if err != nil {
		logger.Error("Error deleting todo item", "err", err)
		return errors.NewInternalError(err)
	}

	if affected, err = row.RowsAffected(); err != nil {
		logger.Error("Error deleting todo item (RowsAffected)", "err", err)
		return errors.NewInternalError(err)
	} else if affected <= 0 {
		logger.Error("Error deleting todo item (No Rows Affected)", "err", err)
		return errors.NewInternalError(fmt.Errorf("no rows affected"))
	}

	return nil
}

func (t *TodoItemRepository) Paginate(ctx context.Context, filter domains.TodoItemFilter) (paginate *domains.TodoItemList, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "TodoItemRepository@Paginate", "filter", filter)
		rows   *sql.Rows
	)

	paginate = &domains.TodoItemList{
		Data: make([]*domains.TodoItem, 0, filter.PerPage+1),
		Paginate: domains.Paginate{
			Offset:  filter.Page,
			Limit:   filter.PerPage,
			HasMore: false,
		},
	}
	rows, err = squirrel.
		Select("id", "description", "due_date").
		From(t.table).
		PlaceholderFormat(squirrel.Dollar).
		Where("($1 = '' or description ILIKE $2)", filter.Description, "%"+filter.Description+"%").
		Where("($3  or due_date >= $4) ", filter.DueDateFrom.IsZero(), filter.DueDateFrom).
		Where("($5  or due_date <= $6) ", filter.DueDateTo.IsZero(), filter.DueDateTo).
		Limit(filter.PerPage + 1).
		Offset((filter.Page - 1) * filter.PerPage).
		RunWith(t.db).
		QueryContext(ctx)

	if err != nil {
		logger.Error("Error during get data", "err", err)
		return nil, errors.NewInternalError(err)
	}

	defer closeRowsQuery(logger, rows)

	for rows.Next() {
		var item domains.TodoItem
		if err = rows.Scan(&item.ID, &item.Description, &item.DueDate); err != nil {
			logger.Error("error during scan row", "err", err)
			continue
		}
		paginate.Data = append(paginate.Data, &item)
	}

	if len(paginate.Data)-int(filter.PerPage) > 0 {
		paginate.Data = paginate.Data[:len(paginate.Data)-1]
		paginate.HasMore = true
	}

	return paginate, nil
}

func (t *TodoItemRepository) Find(ctx context.Context, ID string) (item *domains.TodoItem, err error) {
	var (
		logger = pkg.GetLoggerFromContext(ctx).With("scope", "TodoItemRepository@Find", "ID", ID)
	)

	item = &domains.TodoItem{}
	if err = squirrel.
		Select("id", "description", "due_date").
		From(t.table).
		Where(squirrel.Eq{"id": ID}).
		PlaceholderFormat(squirrel.Dollar).
		RunWith(t.db).
		QueryRowContext(ctx).
		Scan(&item.ID, &item.Description, &item.DueDate); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.NewDataNotFoundError()
		}
		logger.Error("error during get todo item by ID", "err", err)
		return nil, errors.NewInternalError(err)
	}

	return item, nil
}
