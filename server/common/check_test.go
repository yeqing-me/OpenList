package common

import (
	"testing"

	"github.com/yeqing-me/OpenList/v4/internal/model"
)

func TestCoversPath(t *testing.T) {
	tests := []struct {
		name     string
		metaPath string
		reqPath  string
		applySub bool
		want     bool
	}{
		{
			name:     "exact path match with applySub=false",
			metaPath: "/folder",
			reqPath:  "/folder",
			applySub: false,
			want:     true,
		},
		{
			name:     "exact path match with applySub=true",
			metaPath: "/folder",
			reqPath:  "/folder",
			applySub: true,
			want:     true,
		},
		{
			name:     "sub path with applySub=true",
			metaPath: "/folder",
			reqPath:  "/folder/subfolder",
			applySub: true,
			want:     true,
		},
		{
			name:     "sub path with applySub=false",
			metaPath: "/folder",
			reqPath:  "/folder/subfolder",
			applySub: false,
			want:     false,
		},
		{
			name:     "non-sub path with applySub=true",
			metaPath: "/folder",
			reqPath:  "/other",
			applySub: true,
			want:     false,
		},
		{
			name:     "non-sub path with applySub=false",
			metaPath: "/folder",
			reqPath:  "/other",
			applySub: false,
			want:     false,
		},
		{
			name:     "root path covers all with applySub=true",
			metaPath: "/",
			reqPath:  "/any/deep/path",
			applySub: true,
			want:     true,
		},
		{
			name:     "root path exact match",
			metaPath: "/",
			reqPath:  "/",
			applySub: false,
			want:     true,
		},
		{
			name:     "deep sub path with applySub=true",
			metaPath: "/folder",
			reqPath:  "/folder/sub1/sub2/file.txt",
			applySub: true,
			want:     true,
		},
		{
			name:     "sibling paths with applySub=true",
			metaPath: "/folder1",
			reqPath:  "/folder2",
			applySub: true,
			want:     false,
		},
		{
			name:     "case-insensitive exact path match",
			metaPath: "/Folder",
			reqPath:  "/folder",
			applySub: false,
			want:     true,
		},
		{
			name:     "case-insensitive sub path match",
			metaPath: "/Folder",
			reqPath:  "/folder/Subfolder",
			applySub: true,
			want:     true,
		},
		{
			name:     "case-insensitive sibling prefix does not match",
			metaPath: "/Folder",
			reqPath:  "/folder-name",
			applySub: true,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MetaCoversPath(tt.metaPath, tt.reqPath, tt.applySub)
			if got != tt.want {
				t.Errorf("MetaCoversPath(%q, %q, %v) = %v, want %v",
					tt.metaPath, tt.reqPath, tt.applySub, got, tt.want)
			}
		})
	}
}

func TestCanRead(t *testing.T) {
	tests := []struct {
		name   string
		user   *model.User
		meta   *model.Meta
		path   string
		want   bool
		reason string
	}{
		{
			name:   "nil user should allow access",
			user:   nil,
			meta:   nil,
			path:   "/any",
			want:   true,
			reason: "nil user represents internal/system context and bypasses per-user read restrictions",
		},
		{
			name: "nil meta should allow access",
			user: &model.User{
				ID: 1,
			},
			meta:   nil,
			path:   "/any",
			want:   true,
			reason: "nil meta means no restrictions",
		},
		{
			name: "empty ReadUsers list should allow access",
			user: &model.User{
				ID: 1,
			},
			meta: &model.Meta{
				Path:      "/folder",
				ReadUsers: []uint{},
			},
			path:   "/folder",
			want:   true,
			reason: "empty ReadUsers means no user-level restrictions",
		},
		{
			name: "user in ReadUsers list with exact path match",
			user: &model.User{
				ID: 1,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2, 3},
				ReadUsersSub: false,
			},
			path:   "/folder",
			want:   true,
			reason: "user ID 1 is in ReadUsers list",
		},
		{
			name: "user not in ReadUsers list with exact path match",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2, 3},
				ReadUsersSub: false,
			},
			path:   "/folder",
			want:   false,
			reason: "user ID 5 is not in ReadUsers list and path matches",
		},
		{
			name: "user not in ReadUsers list with ReadUsersSub=true for sub path",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2, 3},
				ReadUsersSub: true,
			},
			path:   "/folder/subfolder",
			want:   false,
			reason: "user ID 5 is not in ReadUsers list and ReadUsersSub applies to sub paths",
		},
		{
			name: "user not in ReadUsers list with ReadUsersSub=false for sub path",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2, 3},
				ReadUsersSub: false,
			},
			path:   "/folder/subfolder",
			want:   true,
			reason: "ReadUsersSub=false means restriction doesn't apply to sub paths",
		},
		{
			name: "user in ReadUsers list with ReadUsersSub=true for sub path",
			user: &model.User{
				ID: 2,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2, 3},
				ReadUsersSub: true,
			},
			path:   "/folder/subfolder/deep",
			want:   true,
			reason: "user ID 2 is in ReadUsers list so can access sub paths",
		},
		{
			name: "user not in ReadUsers list for different path",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2, 3},
				ReadUsersSub: false,
			},
			path:   "/other",
			want:   true,
			reason: "meta path doesn't match request path, so restriction doesn't apply",
		},
		{
			name: "root level restriction with ReadUsersSub=true",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:         "/",
				ReadUsers:    []uint{1, 2, 3},
				ReadUsersSub: true,
			},
			path:   "/any/deep/path",
			want:   false,
			reason: "root level restriction with ReadUsersSub affects all paths",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanRead(tt.user, tt.meta, tt.path)
			if got != tt.want {
				t.Errorf("CanRead() = %v, want %v\nReason: %s\nUser ID: %v, Meta: %+v, Path: %s",
					got, tt.want, tt.reason, getUserID(tt.user), tt.meta, tt.path)
			}
		})
	}
}

func TestCanWrite(t *testing.T) {
	tests := []struct {
		name   string
		user   *model.User
		meta   *model.Meta
		path   string
		want   bool
		reason string
	}{
		{
			name:   "nil user should allow access",
			user:   nil,
			meta:   nil,
			path:   "/any",
			want:   true,
			reason: "nil user represents internal/system context and bypasses per-user write restrictions",
		},
		{
			name: "nil meta should allow access",
			user: &model.User{
				ID: 1,
			},
			meta:   nil,
			path:   "/any",
			want:   true,
			reason: "nil meta means no restrictions",
		},
		{
			name: "empty WriteUsers list should allow access",
			user: &model.User{
				ID: 1,
			},
			meta: &model.Meta{
				Path:       "/folder",
				WriteUsers: []uint{},
			},
			path:   "/folder",
			want:   true,
			reason: "empty WriteUsers means no user-level restrictions",
		},
		{
			name: "user in WriteUsers list with exact path match",
			user: &model.User{
				ID: 1,
			},
			meta: &model.Meta{
				Path:          "/folder",
				WriteUsers:    []uint{1, 2, 3},
				WriteUsersSub: false,
			},
			path:   "/folder",
			want:   true,
			reason: "user ID 1 is in WriteUsers list",
		},
		{
			name: "user not in WriteUsers list with exact path match",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:          "/folder",
				WriteUsers:    []uint{1, 2, 3},
				WriteUsersSub: false,
			},
			path:   "/folder",
			want:   false,
			reason: "user ID 5 is not in WriteUsers list and path matches",
		},
		{
			name: "user not in WriteUsers list with WriteUsersSub=true for sub path",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:          "/folder",
				WriteUsers:    []uint{1, 2, 3},
				WriteUsersSub: true,
			},
			path:   "/folder/subfolder",
			want:   false,
			reason: "user ID 5 is not in WriteUsers list and WriteUsersSub applies to sub paths",
		},
		{
			name: "user not in WriteUsers list with WriteUsersSub=false for sub path",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:          "/folder",
				WriteUsers:    []uint{1, 2, 3},
				WriteUsersSub: false,
			},
			path:   "/folder/subfolder",
			want:   true,
			reason: "WriteUsersSub=false means restriction doesn't apply to sub paths",
		},
		{
			name: "user in WriteUsers list with WriteUsersSub=true for sub path",
			user: &model.User{
				ID: 2,
			},
			meta: &model.Meta{
				Path:          "/folder",
				WriteUsers:    []uint{1, 2, 3},
				WriteUsersSub: true,
			},
			path:   "/folder/subfolder/deep",
			want:   true,
			reason: "user ID 2 is in WriteUsers list so can write to sub paths",
		},
		{
			name: "user not in WriteUsers list for different path",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:          "/folder",
				WriteUsers:    []uint{1, 2, 3},
				WriteUsersSub: false,
			},
			path:   "/other",
			want:   true,
			reason: "meta path doesn't match request path, so restriction doesn't apply",
		},
		{
			name: "multiple users with mixed permissions",
			user: &model.User{
				ID: 10,
			},
			meta: &model.Meta{
				Path:          "/folder",
				WriteUsers:    []uint{1, 5, 10, 15},
				WriteUsersSub: true,
			},
			path:   "/folder/file.txt",
			want:   true,
			reason: "user ID 10 is in WriteUsers list",
		},
		{
			name: "write restriction at root level",
			user: &model.User{
				ID: 5,
			},
			meta: &model.Meta{
				Path:          "/",
				WriteUsers:    []uint{1},
				WriteUsersSub: true,
			},
			path:   "/any/path",
			want:   false,
			reason: "only user ID 1 can write when root has WriteUsers restriction",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanWrite(tt.user, tt.meta, tt.path)
			if got != tt.want {
				t.Errorf("CanWrite() = %v, want %v\nReason: %s\nUser ID: %v, Meta: %+v, Path: %s",
					got, tt.want, tt.reason, getUserID(tt.user), tt.meta, tt.path)
			}
		})
	}
}

func TestCanAccessWithReadPermissions(t *testing.T) {
	tests := []struct {
		name     string
		user     *model.User
		meta     *model.Meta
		reqPath  string
		password string
		want     bool
		reason   string
	}{
		{
			name: "user with read permission and correct password",
			user: &model.User{
				ID:         1,
				Role:       model.GENERAL,
				Permission: 0,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2},
				ReadUsersSub: true,
				Password:     "secret",
				PSub:         true,
			},
			reqPath:  "/folder/file.txt",
			password: "secret",
			want:     true,
			reason:   "user in ReadUsers list with correct password",
		},
		{
			name: "user without read permission even with correct password",
			user: &model.User{
				ID:         5,
				Role:       model.GENERAL,
				Permission: 0,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2},
				ReadUsersSub: true,
				Password:     "secret",
				PSub:         true,
			},
			reqPath:  "/folder/file.txt",
			password: "secret",
			want:     false,
			reason:   "user not in ReadUsers list, should be denied before password check",
		},
		{
			name: "user with read permission but wrong password",
			user: &model.User{
				ID:         1,
				Role:       model.GENERAL,
				Permission: 0,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2},
				ReadUsersSub: true,
				Password:     "secret",
				PSub:         true,
			},
			reqPath:  "/folder/file.txt",
			password: "wrong",
			want:     false,
			reason:   "user in ReadUsers list but wrong password",
		},
		{
			name: "user without read permission and no password",
			user: &model.User{
				ID:         5,
				Role:       model.GENERAL,
				Permission: 0,
			},
			meta: &model.Meta{
				Path:         "/folder",
				ReadUsers:    []uint{1, 2},
				ReadUsersSub: true,
			},
			reqPath:  "/folder/file.txt",
			password: "",
			want:     false,
			reason:   "user not in ReadUsers list should be denied",
		},
		{
			name: "case-insensitive exact path still requires password",
			user: &model.User{
				ID:         1,
				Role:       model.GENERAL,
				Permission: 0,
			},
			meta: &model.Meta{
				Path:     "/Folder",
				Password: "secret",
				PSub:     false,
			},
			reqPath:  "/folder",
			password: "wrong",
			want:     false,
			reason:   "changing only path casing must not bypass an exact-path password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanAccess(tt.user, tt.meta, tt.reqPath, tt.password)
			if got != tt.want {
				t.Errorf("CanAccess() = %v, want %v\nReason: %s",
					got, tt.want, tt.reason)
			}
		})
	}
}

// Helper function to safely get user ID
func getUserID(user *model.User) uint {
	if user == nil {
		return 0
	}
	return user.ID
}

func TestWritePermissionCombinations(t *testing.T) {
	tests := []struct {
		name string
		user *model.User
		meta *model.Meta
		path string
		want bool
	}{
		{
			name: "user has CanWriteContent and is in WriteUsers whitelist",
			user: &model.User{ID: 1, Permission: 1 << 3},
			meta: &model.Meta{Path: "/folder", WriteUsers: []uint{1}},
			path: "/folder",
			want: true,
		},
		{
			name: "user has CanWriteContent but is not in WriteUsers whitelist",
			user: &model.User{ID: 1, Permission: 1 << 3},
			meta: &model.Meta{Path: "/folder", WriteUsers: []uint{2, 3}},
			path: "/folder",
			want: false,
		},
		{
			name: "user lacks CanWriteContent",
			user: &model.User{ID: 1, Permission: 0},
			meta: &model.Meta{Path: "/folder", WriteUsers: []uint{1}},
			path: "/folder",
			want: false,
		},
		{
			name: "empty WriteUsers allows user with CanWriteContent",
			user: &model.User{ID: 1, Permission: 1 << 3},
			meta: &model.Meta{Path: "/folder", WriteUsers: []uint{}},
			path: "/folder",
			want: true,
		},
		{
			name: "nil meta allows user with CanWriteContent",
			user: &model.User{ID: 1, Permission: 1 << 3},
			meta: nil,
			path: "/folder",
			want: true,
		},
		{
			name: "WriteUsersSub=false skips whitelist for subdirectory",
			user: &model.User{ID: 5, Permission: 1 << 3},
			meta: &model.Meta{Path: "/folder", WriteUsers: []uint{1, 2}, WriteUsersSub: false},
			path: "/folder/subfolder",
			want: true,
		},
		{
			name: "root level whitelist denies non-whitelisted user",
			user: &model.User{ID: 5, Permission: 1 << 3},
			meta: &model.Meta{Path: "/", WriteUsers: []uint{1, 2}, WriteUsersSub: true},
			path: "/any/path",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.user.CanWriteContent() && CanWrite(tt.user, tt.meta, tt.path)
			if got != tt.want {
				t.Errorf("permission check = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions to safely extract meta fields
func getMetaPath(meta *model.Meta) string {
	if meta == nil {
		return "nil"
	}
	return meta.Path
}

func getMetaWriteUsers(meta *model.Meta) []uint {
	if meta == nil {
		return nil
	}
	return meta.WriteUsers
}

func getMetaWriteUsersSub(meta *model.Meta) bool {
	if meta == nil {
		return false
	}
	return meta.WriteUsersSub
}
