package services_test

import (
	"example/devbook/internal/config"
	"example/devbook/internal/services"
	"testing"
)

func TestMain(m *testing.M) {
	config.Load()
	m.Run()
}

func TestGetUserRelation(t *testing.T) {
	t.Run("When user exist", func(t *testing.T) {
		// TODO: fix id fixed
		// Try some kind of clear database
		result, err := services.GetUserRelation(1)

		if err != nil {
			t.Error("error: ", err)
		}

		// fmt.Println(result)

		if len(result.Posts) == 0 {
			t.Error("should fill Posts: ", err)
		}

		if len(result.Followers) == 0 {
			t.Error("should fill Posts: ", err)
		}

		if len(result.Following) == 0 {
			t.Error("should fill Posts: ", err)
		}
	})

	t.Run("When user doesnt exist", func(t *testing.T) {
		_, err := services.GetUserRelation(-999)

		if err == nil {
			t.Error("This should generate an error: ", err)
		}
	})
}
