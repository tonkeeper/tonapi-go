package tonapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tonkeeper/tongo"
	"github.com/tonkeeper/tongo/tlb"
)

// TestGetAccountStateFrozen checks that GetAccountState correctly maps a
// "frozen" blockchain account into tlb.ShardAccount instead of leaving the
// Account/AccountState sum types unset, which produced an invalid,
// undefined on-chain state representation.
func TestGetAccountStateFrozen(t *testing.T) {
	const frozenHash = "f4a8e6b1c3d5a7f9e1c3a5b7d9f1e3c5a7b9d1f3e5c7a9b1d3f5e7c9a1b3d5f7"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"address": "0:97264395BD65A255A429B11326C84128B7D70FFED7949ABAE3036D506BA38621",
			"balance": 123,
			"extra_balance": [],
			"last_transaction_lt": 456,
			"frozen_hash": "` + frozenHash + `",
			"status": "frozen",
			"storage": {"used_cells":0,"used_bits":0,"used_public_cells":0,"last_paid":0,"due_payment":0},
			"libraries": []
		}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, &Security{})
	require.NoError(t, err)

	accountID, err := tongo.ParseAccountID("0:97264395BD65A255A429B11326C84128B7D70FFED7949ABAE3036D506BA38621")
	require.NoError(t, err)

	shardAccount, err := client.GetAccountState(context.Background(), accountID)
	require.NoError(t, err)

	require.Equal(t, tlb.SumType("Account"), shardAccount.Account.SumType)
	require.EqualValues(t, 123, shardAccount.Account.Account.Storage.Balance.Grams)
	require.Equal(t, "AccountFrozen", string(shardAccount.Account.Account.Storage.State.SumType))
	require.Equal(t, frozenHash, shardAccount.Account.Account.Storage.State.AccountFrozen.StateHash.Hex())
}
