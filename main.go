/*
*************************************************

	  _                     _        ____ ____
	 | |    ___  ___  _ __ (_)_ __  / ___/ ___|
	 | |   / _ \/ _ \| '_ \| | '_ \| |   \___ \
	 | |__|  __/ (_) | | | | | | | | |___ ___) |
	 |_____\___|\___/|_| |_|_|_| |_|\____|____/

	* @Author: LeoinCS
	* @Date: 2025-10-05 14:56:08
	* @Last Modified by:   LeoinCS
	* @Last Modified time: 2025-10-05 14:56:08

*************************************************
*/
package main

import (
	"github.com/gin-gonic/gin"
)

type Page struct {
	Book string `json:"book"`
	Page string `json:"page"`
}

type DeleteRequest struct {
	Book  string `json:"book"`
	Index int    `json:"index"`
}

// 创建Book实例
var (
	RB = &RandomBook{}
	HB = &HappyBook{}
	LB = &LaughBook{}
)

// CORS中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func AddPage(c *gin.Context) {
	var page Page
	if err := c.ShouldBindJSON(&page); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if page.Book == "random" {
		idx := len(RB.Book)
		RB.AddPage(RandomPage{Sentence: page.Page, Index: idx})
	} else if page.Book == "happy" {
		idx := len(HB.Book)
		HB.AddPage(HappyPage{Sentence: page.Page, Index: idx})
	} else if page.Book == "laugh" {
		idx := len(LB.Book)
		LB.AddPage(LaughPage{Sentence: page.Page, Index: idx})
	} else {
		c.JSON(400, gin.H{"error": "invalid book type"})
		return
	}
	c.JSON(200, gin.H{"message": "page added", "page": page})
}

// 获取所有页面（管理员功能）
func GetAllPages(c *gin.Context) {
	allPages := gin.H{
		"random": RB.Book,
		"happy":  HB.Book,
		"laugh":  LB.Book,
	}
	c.JSON(200, gin.H{
		"message": "all pages",
		"books":   allPages,
	})
}

// 删除页面（管理员功能）
func DeletePage(c *gin.Context) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	switch req.Book {
	case "random":
		if req.Index >= 0 && req.Index < len(RB.Book) {
			// 删除指定索引的页面
			RB.Book = append(RB.Book[:req.Index], RB.Book[req.Index+1:]...)
			// 重新索引
			for i := range RB.Book {
				RB.Book[i].Index = i
			}
		}
	case "happy":
		if req.Index >= 0 && req.Index < len(HB.Book) {
			HB.Book = append(HB.Book[:req.Index], HB.Book[req.Index+1:]...)
			for i := range HB.Book {
				HB.Book[i].Index = i
			}
		}
	case "laugh":
		if req.Index >= 0 && req.Index < len(LB.Book) {
			LB.Book = append(LB.Book[:req.Index], LB.Book[req.Index+1:]...)
			for i := range LB.Book {
				LB.Book[i].Index = i
			}
		}
	default:
		c.JSON(400, gin.H{"error": "invalid book type"})
		return
	}

	c.JSON(200, gin.H{"message": "page deleted"})
}

func Random(c *gin.Context) {
	page := RB.GetPage()
	c.JSON(200, gin.H{
		"message": "random",
		"page":    page,
	})
}

func Happy(c *gin.Context) {
	page := HB.GetPage()
	c.JSON(200, gin.H{
		"message": "happy",
		"page":    page,
	})
}

func Laugh(c *gin.Context) {
	page := LB.GetPage()
	c.JSON(200, gin.H{
		"message": "laugh",
		"page":    page,
	})
}

func main() {
	r := gin.Default()

	// 添加CORS中间件
	r.Use(CORSMiddleware())

	// 静态文件服务
	r.StaticFile("/", "./index.html")
	r.StaticFile("/index.html", "./index.html")

	// 用户功能API
	r.GET("/api/random", Random)
	r.GET("/api/happy", Happy)
	r.GET("/api/laugh", Laugh)

	// 管理员功能API
	r.POST("/api/add", AddPage)
	r.GET("/api/all", GetAllPages)
	r.DELETE("/api/delete", DeletePage) // 删除功能路由

	// 健康检查端点
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "message": "LifeBook API is running"})
	})

	r.Run(":8080")
}
