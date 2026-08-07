package split

import (
	"math"
	"testing"
)

func TestSplitTwoPeople(t *testing.T) {
	// A 付了 100，B 付了 0，均摊每人 50，A 应收 50，B 应付 50
	items := []Item{
		{PaidBy: "A", Amount: 100},
		{PaidBy: "B", Amount: 0},
	}
	got := Split(items)
	if len(got) != 2 {
		t.Fatal("应有 2 人")
	}
	for _, p := range got {
		switch p.Name {
		case "A":
			if p.Amount != 50 {
				t.Errorf("A 应收 50，实际 %f", p.Amount)
			}
		case "B":
			if p.Amount != -50 {
				t.Errorf("B 应付 50，实际 %f", p.Amount)
			}
		}
	}
}

func TestSplitEqual(t *testing.T) {
	// 每人付了同样多，互相不欠
	items := []Item{
		{PaidBy: "A", Amount: 30},
		{PaidBy: "B", Amount: 30},
	}
	got := Split(items)
	for _, p := range got {
		if math.Abs(p.Amount) > 0.01 {
			t.Errorf("%s 不应有余额: %f", p.Name, p.Amount)
		}
	}
}

func TestSettleDebt(t *testing.T) {
	// A 应收 50，B 应付 30，C 应付 20
	// 方案：B→A 30，C→A 20
	balances := []Person{
		{Name: "A", Amount: 50},
		{Name: "B", Amount: -30},
		{Name: "C", Amount: -20},
	}
	transfers := Settle(balances)
	if len(transfers) != 2 {
		t.Fatalf("应有 2 笔转账，实际 %d", len(transfers))
	}
	totalToA := 0.0
	for _, tr := range transfers {
		if tr.To == "A" {
			totalToA += tr.Amount
		}
	}
	if math.Abs(totalToA-50) > 0.01 {
		t.Errorf("A 应收 50，实际 %f", totalToA)
	}
}

func TestEmptyItems(t *testing.T) {
	if Split(nil) != nil {
		t.Fatal("空列表应返回 nil")
	}
}
