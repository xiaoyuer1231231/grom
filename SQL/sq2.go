package SQL

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// 题目2：事务语句
// 假设有两个表： accounts 表（包含字段 id 主键， balance 账户余额）和 transactions 表（包含字段 id 主键， from_account_id 转出账户ID， to_account_id 转入账户ID， amount 转账金额）。
//
// 要求 ：
// 编写一个事务，实现从账户 A 向账户 B 转账 100 元的操作。在事务中，需要先检查账户 A 的余额是否足够，如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元，并在 transactions 表中记录该笔转账信息。如果余额不足，则回滚事务。
type Accounts struct {
	ID      uint    `gorm:"primary_key;comment:账户ID"`
	Balance float64 `gorm:"comment:账户余额"`
}
type Transactions struct {
	ID            uint    `gorm:"primary_key;comment:账户ID"`
	FromAccountId uint    `gorm:"comment:转出账户ID"`
	ToAccountId   uint    `gorm:"comment:转入账户ID"`
	Amount        float64 `gorm:"comment:转出金额"`
	State         int
}

func SqlRun(db *gorm.DB) {
	//err := db.AutoMigrate(&Accounts{})
	//if err != nil {
	//	return
	//}
	//db.AutoMigrate(&Transactions{})
	//accounts := []*Accounts{
	//	{Balance: 500}, {Balance: 0},
	//}
	//db.Model(&Accounts{}).Create(&accounts)
	err := accountAmount(db, 1, 2, 100)
	if err != nil {
		return
	}
}

func accountAmount(db *gorm.DB, fromAccountId uint, toAccountId uint, amount float64) error {
	var fromAccount Accounts
	result := db.Debug().Where("balance>= ? AND id=?", amount, fromAccountId).First(&fromAccount)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("转出账户不存在或余额不足")
		}
		return fmt.Errorf("查询转出账户失败: %w", result.Error)
	}
	var toAccount Accounts
	resultAccount := db.Debug().Where(" id=?", toAccountId).First(&toAccount)
	if resultAccount.Error != nil {
		if errors.Is(resultAccount.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("转入账户不存在")
		}
		return fmt.Errorf("查询转入账户失败: %w", resultAccount.Error)
	}

	// 执行转账事务
	err := db.Transaction(func(tx *gorm.DB) error {
		// 先记录转账记录
		var transaction Transactions
		transaction.ToAccountId = toAccountId
		transaction.FromAccountId = fromAccountId
		transaction.Amount = amount
		transaction.State = 0 //待转
		result := tx.Model(&Transactions{}).Create(&transaction)
		if result.Error != nil {
			return fmt.Errorf("账户记录表记录失败: %w", result.Error)
		}

		resultAccount := tx.Model(&Accounts{}).
			Where("id = ? AND balance >= ?", fromAccountId, amount).
			Update("balance", gorm.Expr("balance - ?", amount))

		if resultAccount.Error != nil {
			return fmt.Errorf("扣款失败: %w", resultAccount.Error)
		}
		if resultAccount.RowsAffected == 0 {
			// 更新转账记录状态为失败
			tx.Model(&Transactions{}).Where("id = ?", transaction.ID).
				Update("State", 2) //扣款失败
			return fmt.Errorf("余额不足或账户不存在")
		}

		// 增加转入账户余额
		if err := tx.Model(&Accounts{}).Where("id = ?", toAccountId).
			Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
			return err
		}
		if err := tx.Model(&Transactions{}).Where("id = ?", transaction.ID).
			Update("State", "1").Error; err != nil {
			return err
		}
		//fmt.Println("测试回滚 - 事务将回滚")
		//return fmt.Errorf("测试回滚")
		return nil
	})

	if err != nil {
		return fmt.Errorf("转账失败: %w", err)
	}

	fmt.Println("转账成功!")
	return nil
}
