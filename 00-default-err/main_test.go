package defaulterr

import (
	"context"
	"database/sql"

	// "errors-management/database"

	// "example/database"
	"log"
	"testing"
)

func TestAddPoint(t *testing.T) {

	userService := NewUserService(&sql.DB{})

	err := userService.AddPoint(context.TODO(), "ID-123", 10)
	if err != nil {
		log.Println(err.Error())
	}

}
