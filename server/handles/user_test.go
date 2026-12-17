package handles

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/db"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupCreateUserTest(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	database, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conf.Conf = conf.DefaultConfig(t.TempDir())
	db.Init(database)
}

func TestCreateUserPermissionDefault(t *testing.T) {
	setupCreateUserTest(t)

	zero := int32(0)
	custom := int32(1 << 3)
	tests := []struct {
		name       string
		username   string
		permission *int32
		want       int32
	}{
		{name: "omitted", username: "default-user", want: model.FullPermission},
		{name: "explicit zero", username: "zero-user", permission: &zero, want: 0},
		{name: "explicit custom", username: "custom-user", permission: &custom, want: custom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			payload := map[string]any{
				"username":  tc.username,
				"password":  "secret",
				"base_path": "/",
				"role":      model.GENERAL,
			}
			if tc.permission != nil {
				payload["permission"] = *tc.permission
			}
			body, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			req := httptest.NewRequest(http.MethodPost, "/api/admin/user/create", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			ctx.Request = req
			CreateUser(ctx)
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
			}
			user, err := db.GetUserByName(tc.username)
			if err != nil {
				t.Fatal(err)
			}
			if user.Permission != tc.want {
				t.Fatalf("permission = %d, want %d", user.Permission, tc.want)
			}
		})
	}
}
