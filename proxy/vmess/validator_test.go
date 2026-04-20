package vmess_test

import (
	"testing"

	"runtimed.local/core/module-v1/common"
	"runtimed.local/core/module-v1/common/protocol"
	"runtimed.local/core/module-v1/common/uuid"
	. "runtimed.local/core/module-v1/proxy/vmess"
)

func toAccount(a *Account) protocol.Account {
	account, err := a.AsAccount()
	common.Must(err)
	return account
}

func BenchmarkUserValidator(b *testing.B) {
	for i := 0; i < b.N; i++ {
		v := NewTimedUserValidator()

		for j := 0; j < 1500; j++ {
			id := uuid.New()
			v.Add(&protocol.MemoryUser{
				Email: "test",
				Account: toAccount(&Account{
					Id: id.String(),
				}),
			})
		}

		common.Close(v)
	}
}
