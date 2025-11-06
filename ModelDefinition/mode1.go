package ModelDefinition

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 假设你要开发一个博客系统，有以下几个实体： User （用户）、 Post （文章）、 Comment （评论）。
//
// 要求 ：
// 使用Gorm定义 User 、 Post 和 Comment 模型，其中 User 与 Post 是一对多关系（一个用户可以发布多篇文章）， Post 与 Comment 也是一对多关系（一篇文章可以有多个评论）。
//
// 编写Go代码，使用Gorm创建这些模型对应的数据库表。
//
// 基于上述博客系统的模型定义。
//
// 要求 ：
// 编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
//
// 编写Go代码，使用Gorm查询评论数量最多的文章信息。
type User struct {
	ID    uint `gorm:"primarykey"`
	Name  string
	Age   int
	count int    `gorm:"default:0"`
	Posts []Post `gorm:"foreignKey:UserID"` // 一个用户有多篇文章
}
type Post struct {
	ID           uint `gorm:"primarykey"`
	Title        string
	CommentState string
	UserID       uint `gorm:"comment:用户ID"` // 外键字段
	User         User
	Comments     []Comment `gorm:"foreignKey:PostID"` // 一篇文章有多个评论
}
type Comment struct {
	ID           uint `gorm:"primarykey"`
	CommentTitle string
	PostID       uint `gorm:"comment:文章ID"` // 外键，指向文章
	Post         Post
}

func Mode1Run() {
	// 1\使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
	db := intDb()
	//err := db.AutoMigrate(&User{}, &Post{}, &Comment{})
	//if err != nil {
	//	log.Fatal("迁移失败:", err)
	//}
	//var user User
	//user.Name = "张三"
	//db.Preload("Posts").First(&user)
	//fmt.Printf("用户: %s\n", user.Name)
	//fmt.Printf("文章数量: %d\n", len(user.Posts))
	//for i, post := range user.Posts {
	//	fmt.Printf("%d. ID: %d, 名称: %s, 用户id: %s",
	//		i+1, post.ID, post.Title, post.UserID)
	//}
	//fmt.Println("=== 3. 预加载用户文章及文章的评论 ===")
	//db.Preload("Posts.Comments").First(&user)
	//fmt.Printf("用户: %s\n", user.Name)
	//for i, post := range user.Posts {
	//	fmt.Printf("  文章%d: 《%s》\n", i+1, post.Title)
	//	fmt.Printf("    评论数量: %d\n", len(post.Comments))
	//	for j, comment := range post.Comments {
	//		fmt.Printf("      评论%d: %s\n", j+1, comment.CommentTitle)
	//	}
	//}

	//编写Go代码，使用Gorm查询评论数量最多的文章信息。
	//PostWithCommentCountEmbed, error := Mode2Run()
	//if error != nil {
	//	log.Fatal(error)
	//}
	//for i, post := range PostWithCommentCountEmbed {
	//	fmt.Printf("%d. ID: %d, 名称: %s, 用户id: %s, 数量: %s",
	//		i+1, post.ID, post.Title, post.UserID, post.CommentCount)
	//}
	//log.Println("所有表创建成功!")
	//3、为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。

	//post := Post{Title: "22", UserID: 1}
	//db.Create(&post)
	//为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
	var comment Comment
	db.Where("post_id = ?", 1).First(&comment)

	if comment.ID != 0 {
		db.Debug().Delete(&comment) // 这会触发 AfterDelete 钩子
	}
 
}

// 查询结果结构体
type PostWithCommentCountEmbed struct {
	ID           uint   `json:"id"`
	Title        string `json:"title"`
	UserID       uint   `json:"user_id"` // 注意：您的查询返回 user_id 而不是 author_id
	CommentCount int64  `json:"comment_count"`
}

func Mode2Run() ([]PostWithCommentCountEmbed, error) {
	var postWithCommentCountEmbed []PostWithCommentCountEmbed
	db := intDb()
	query := `
      SELECT a.id, a.title,a.user_id,COUNT(c.id) AS comment_count FROM posts a 
          LEFT JOIN comments c ON a.id = c.post_id GROUP BY a.id 
                                                   ORDER BY comment_count DESC LIMIT 1`

	err := db.Raw(query).Scan(&postWithCommentCountEmbed)
	if err.Error != nil {
		log.Fatal(err)
		return nil, err.Error
	}
	return postWithCommentCountEmbed, nil
}

// 创建钩子函数
func (p *Post) AfterCreate(tx *gorm.DB) (err error) {
	if p.UserID == 0 {
		return nil
	}
	// 更新用户的文章数量和最后发文时间
	result := tx.Model(&User{}).
		Where("id = ?", p.UserID).
		Update("count", gorm.Expr("count + ?", 1))
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (c *Comment) AfterDelete(tx *gorm.DB) (err error) {
	fmt.Println("=== Comment AfterCreate 钩子开始执行 ===")
	if c.PostID == 0 {
		return nil
	}
	// 更新用户的文章数量和最后发文时间
	var commentCount int64
	query := `SELECT COUNT(*) AS comment_count FROM comments WHERE post_id = ?`

	resultError := tx.Raw(query, c.PostID).Scan(&commentCount)
	if resultError.Error != nil {
		return resultError.Error
	}
	result := tx.Model(&Post{}).
		Where("id = ?", c.ID).
		Update("comment_state", "无评论")
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func intDb() *gorm.DB {
	db, err := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/go?charset=utf8mb4&parseTime=True&loc=Local"))
	if err != nil {
		panic(err)

	}
	return db
}
