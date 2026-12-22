package mem_test

import (
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/storetest"
)

func TestAccountsConformance(t *testing.T) {
	storetest.RunAccounts(t, func(t *testing.T) storetest.AccountStore { return mem.New() })
}

func TestOAuthConformance(t *testing.T) {
	storetest.RunOAuth(t, func(t *testing.T) storetest.OAuthStore { return mem.New() })
}
