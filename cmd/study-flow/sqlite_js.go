package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"syscall/js"
)

// The browser's SQLite connection lives in one dedicated Worker. Use the same
// database/sql transactions and migrations as the native driver.
type browserSQLite struct{}
type connection struct{ db js.Value }
type result struct{ id, changes int64 }
type rows struct {
	names  []string
	values js.Value
	index  int
}

func (browserSQLite) Open(string) (driver.Conn, error) {
	return &connection{js.Global().Get("studyDB")}, nil
}

func (c *connection) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *connection) Close() error                        { return nil }

// The single connection serializes reads and writes just like native SQLite.
func (c *connection) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if opts.Isolation != 0 {
		return nil, errors.New("неизвестный режим транзакции")
	}
	return c.Begin()
}

func (c *connection) Begin() (driver.Tx, error) {
	_, err := c.exec("BEGIN", nil)
	return c, err
}
func (c *connection) Commit() error {
	_, err := c.exec("COMMIT", nil)
	return err
}
func (c *connection) Rollback() error {
	_, err := c.exec("ROLLBACK", nil)
	return err
}

// No values are interpolated into SQL. Only schema migrations use multiple
// statements, and they have no bound parameters.
func (c *connection) execute(query string, args []driver.NamedValue) (data js.Value, err error) {
	defer func() {
		if fault := recover(); fault != nil {
			if e, ok := fault.(js.Error); ok {
				err = errors.New(e.Error())
				return
			}
			panic(fault)
		}
	}()
	if len(args) == 0 {
		return c.db.Call("exec", query), nil
	}
	params := make([]any, len(args))
	for i, arg := range args {
		params[i] = arg.Value
		if b, ok := arg.Value.(bool); ok {
			params[i] = 0
			if b {
				params[i] = 1
			}
		}
	}
	return c.db.Call("exec", query, params), nil
}

func (c *connection) exec(query string, args []driver.NamedValue) (driver.Result, error) {
	if _, err := c.execute(query, args); err != nil {
		return nil, err
	}
	changes := c.db.Call("getRowsModified").Int()
	meta, err := c.execute("SELECT last_insert_rowid()", nil)
	if err != nil {
		return nil, err
	}
	return result{int64(meta.Index(0).Get("values").Index(0).Index(0).Float()), int64(changes)}, nil
}
func (c *connection) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.exec(query, args)
}
func (r result) LastInsertId() (int64, error) { return r.id, nil }
func (r result) RowsAffected() (int64, error) { return r.changes, nil }

func (c *connection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := c.execute(query, args)
	if err != nil {
		return nil, err
	}
	r := &rows{}
	if data.Length() > 0 {
		columns := data.Index(0).Get("columns")
		for i := 0; i < columns.Length(); i++ {
			r.names = append(r.names, columns.Index(i).String())
		}
		r.values = data.Index(0).Get("values")
	}
	return r, nil
}
func (r *rows) Columns() []string { return r.names }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.values.IsUndefined() || r.index >= r.values.Length() {
		return io.EOF
	}
	row := r.values.Index(r.index)
	r.index++
	for i := range dest {
		value := row.Index(i)
		switch value.Type() {
		case js.TypeNull:
			dest[i] = nil
		case js.TypeString:
			dest[i] = value.String()
		case js.TypeNumber:
			dest[i] = int64(value.Float())
		default:
			return errors.New("неизвестный тип значения SQLite")
		}
	}
	return nil
}

func init() { sql.Register("sqlite3", browserSQLite{}) }
