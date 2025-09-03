package deps

import (
	"database/sql"

	"github.com/milito-78/todolist_challenge/configs"
)

type Requirements struct {
	Config          configs.Config
	MysqlConnection *sql.DB
}
