package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/usememos/memos/store"
)

func TestSetAuthResultInContextWithClaims(t *testing.T) {
	ctx := SetAuthResultInContext(context.Background(), &AuthResult{
		Claims: &UserClaims{
			UserID:   7,
			Username: "alice",
			Role:     string(store.RoleAdmin),
			Status:   string(store.Normal),
		},
		AccessToken: "jwt-token",
	})

	require.Equal(t, int32(7), GetUserID(ctx))
	require.Equal(t, "jwt-token", GetAccessToken(ctx))
	require.Equal(t, "alice", GetUserClaims(ctx).Username)
	require.Equal(t, string(store.RoleAdmin), GetUserClaims(ctx).Role)
}

func TestSetAuthResultInContextWithUser(t *testing.T) {
	ctx := SetAuthResultInContext(context.Background(), &AuthResult{
		User: &store.User{
			ID:        9,
			Username:  "bot",
			Role:      store.RoleUser,
			RowStatus: store.Normal,
		},
		AccessToken: "memos_pat_example",
	})

	require.Equal(t, int32(9), GetUserID(ctx))
	require.Equal(t, "memos_pat_example", GetAccessToken(ctx))

	claims := GetUserClaims(ctx)
	require.NotNil(t, claims)
	require.Equal(t, int32(9), claims.UserID)
	require.Equal(t, "bot", claims.Username)
	require.Equal(t, string(store.RoleUser), claims.Role)
	require.Equal(t, string(store.Normal), claims.Status)
}
