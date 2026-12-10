package inventory

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestAverageCost(t *testing.T) {
	t.Parallel()
	known := func(v int32) pgtype.Int4 { return pgtype.Int4{Int32: v, Valid: true} }
	unknown := pgtype.Int4{}
	for name, tc := range map[string]struct {
		balance int
		average pgtype.Int4
		qty     int
		cost    int64
		want    pgtype.Int4
	}{
		"primeira entrada":             {0, unknown, 10, 500, known(500)},
		"saldo zerado ignora o antigo": {0, known(900), 4, 500, known(500)},
		"pondera":                      {10, known(500), 30, 900, known(800)},
		"arredonda a metade para cima": {1, known(1), 1, 2, known(2)},
		"saldo sem custo conhecido":    {5, unknown, 5, 300, known(300)},
		"estorno desfaz":               {40, known(800), -30, 900, known(500)},
		"estorno de tudo mantém":       {10, known(500), -10, 500, known(500)},
		"estorno que daria negativo":   {10, known(100), -5, 900, known(100)},
		"estorno sem custo conhecido":  {10, unknown, -5, 900, unknown},
	} {
		if got := averageCost(tc.balance, tc.average, tc.qty, tc.cost); got != tc.want {
			t.Errorf("%s: %v, esperado %v", name, got, tc.want)
		}
	}
}
