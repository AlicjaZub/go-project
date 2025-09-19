package app

import (
	"database/sql"
	"fmt"
	"goProject/internal/api"
	"goProject/internal/store"
	"goProject/migrations"
	"log"
	"net/http"
	"os"
)

type Application struct {
	Logger *log.Logger
	WorkoutHandler *api.WorkoutHandler
	DB *sql.DB 
}

func NewApplicaiton() (*Application, error) {
	pgDB, err := store.Open()
	if err != nil {
		return nil, err
	}

	err = store.MigarteFS(pgDB, migrations.FS, ".")

	if err != nil {
		panic(err)
	}
	
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	// stores
	workoutStore := store.NewPostgresWorkoutStore(pgDB)
	

	// handlers
	workoutHandler := api.NewWorkoutHandler(workoutStore, logger)

	app := &Application{
		Logger: logger, 
		WorkoutHandler: workoutHandler, 
		DB: pgDB,
	}

	return app, nil
}


func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Status is available\n")
}