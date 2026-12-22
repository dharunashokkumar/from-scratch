package pg_test

import (
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg/pgtest"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/storetest"
)

func TestAccountsConformance(t *testing.T) {
	storetest.RunAccounts(t, func(t *testing.T) storetest.AccountStore { return pgtest.Store(t) })
}

func TestOAuthConformance(t *testing.T) {
	storetest.RunOAuth(t, func(t *testing.T) storetest.OAuthStore { return pgtest.Store(t) })
}
