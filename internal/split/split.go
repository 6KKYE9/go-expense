package split

import (
	"fmt"
	"math"
	"sort"
)

type Person struct {
	Name   string
	Amount float64 // 应付金额
}

// Item 记录一笔开销。PaidBy 是付款人，Amount 是金额。
type Item struct {
	PaidBy string
	Amount float64
}

// persons 是所有参与人名字（去重）。
func allPersons(items []Item) []string {
	seen := map[string]bool{}
	for _, it := range items {
		seen[it.PaidBy] = true
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Split 计算每个人该付多少。按总金额均摊，扣除自己已付的。
// 结果中 Amount 为正表示该收钱，为负表示该付钱。
func Split(items []Item) []Person {
	names := allPersons(items)
	n := float64(len(names))
	if n == 0 {
		return nil
	}

	var total float64
	paid := map[string]float64{}
	for _, it := range items {
		total += it.Amount
		paid[it.PaidBy] += it.Amount
	}

	share := total / n
	share = math.Round(share*100) / 100 // 保留两位小数

	var result []Person
	for _, name := range names {
		balance := paid[name] - share
		balance = math.Round(balance*100) / 100
		result = append(result, Person{Name: name, Amount: balance})
	}
	return result
}

// Settle 计算最少转账方案。结果中 From 转 To，Amount 是金额。
type Transfer struct {
	From   string
	To     string
	Amount float64
}

func Settle(balances []Person) []Transfer {
	// 分成要收钱和要付钱两拨
	var creditors, debtors []Person
	for _, p := range balances {
		if p.Amount > 0 {
			creditors = append(creditors, p)
		} else if p.Amount < 0 {
			debtors = append(debtors, Person{Name: p.Name, Amount: -p.Amount})
		}
	}
	if len(creditors) == 0 || len(debtors) == 0 {
		return nil
	}

	// 贪心匹配：应收最大的配应付最大的
	sort.Slice(creditors, func(i, j int) bool { return creditors[i].Amount > creditors[j].Amount })
	sort.Slice(debtors, func(i, j int) bool { return debtors[i].Amount > debtors[j].Amount })

	var transfers []Transfer
	ci, di := 0, 0
	for ci < len(creditors) && di < len(debtors) {
		c := creditors[ci]
		d := debtors[di]
		amount := math.Min(c.Amount, d.Amount)
		amount = math.Round(amount*100) / 100
		if amount > 0 {
			transfers = append(transfers, Transfer{
				From:   d.Name,
				To:     c.Name,
				Amount: amount,
			})
		}
		creditors[ci].Amount = math.Round((c.Amount-amount)*100) / 100
		debtors[di].Amount = math.Round((d.Amount-amount)*100) / 100
		if creditors[ci].Amount == 0 {
			ci++
		}
		if debtors[di].Amount == 0 {
			di++
		}
	}
	return transfers
}

func Round(f float64) float64 {
	return math.Round(f*100) / 100
}

var _ = fmt.Println // 保留 import（后续可能用）
