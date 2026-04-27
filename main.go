package main

import (
	"context"
	"fmt"
	"restapi/simple_connection"
	"restapi/simple_sql"
	"time"
)

func main() {

	ctx := context.Background()

	conn, err := simple_connection.CreateConnection(ctx)
	if err != nil {
		panic(err)
	}

	err = simple_sql.CreateTable(ctx, conn)
	if err != nil {
		panic(err)
	}

	tasks, err := simple_sql.SelectRows(ctx, conn)
	if err != nil {
		panic(err)
	}

	for _, task := range tasks {
		if task.Id == 4 {
			task.Title = "Покормить кошку"
			task.Description = "Отсыпать кошке 30 грамм корма"
			task.Completed = true
			now := time.Now()
			task.CompletedAt = &now

			if err := simple_sql.UpdateTask(ctx, conn, task); err != nil {
				panic(err)
			}

			break
		}
	}

	fmt.Println("succeed!")

}
