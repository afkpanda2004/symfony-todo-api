package simple_sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func SelectRows(ctx context.Context, conn *pgx.Conn) ([]TaskModel, error) {

	sqlQuery := `

	SELECT id, title, description, completed, created_at, completed_at
	FROM tasks
	ORDER BY id DESC
	
	`

	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tasks := make([]TaskModel, 0)

	for rows.Next() {
		var task TaskModel

		err := rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
			&task.CompletedAt,
		)

		tasks = append(tasks, task)
		if err != nil {
			return nil, err
		}
		printTask(task)
	}

	return tasks, nil

}

func printTask(task TaskModel) {

	fmt.Println("----------------------------")
	fmt.Println("id:", task.Id)
	fmt.Println("title:", task.Title)
	fmt.Println("des:", task.Description)
	fmt.Println("completed:", task.Completed)
	fmt.Println("createAt:", task.CreatedAt)
	fmt.Println("completedAt:", task.CompletedAt)

}
