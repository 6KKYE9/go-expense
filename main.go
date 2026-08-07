package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go-expense/internal/split"
)

func run() error {
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		return fmt.Errorf("用法: go-expense <人名>=<金额> [<人名>=<金额> ...]")
	}

	var items []split.Item
	for _, a := range args {
		parts := strings.SplitN(a, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("格式不对: %s，要 人名=金额", a)
		}
		name := strings.TrimSpace(parts[0])
		amount, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err != nil {
			return fmt.Errorf("金额不对: %s", parts[1])
		}
		items = append(items, split.Item{PaidBy: name, Amount: amount})
	}

	balances := split.Split(items)
	fmt.Println("余额：")
	for _, p := range balances {
		if p.Amount > 0 {
			fmt.Printf("  %s 应收 %.2f\n", p.Name, p.Amount)
		} else if p.Amount < 0 {
			fmt.Printf("  %s 应付 %.2f\n", p.Name, -p.Amount)
		} else {
			fmt.Printf("  %s 已平\n", p.Name)
		}
	}

	transfers := split.Settle(balances)
	if len(transfers) > 0 {
		fmt.Println("\n转账方案：")
		for _, tr := range transfers {
			fmt.Printf("  %s → %s %.2f\n", tr.From, tr.To, tr.Amount)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
