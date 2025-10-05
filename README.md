# LifeBook - 生活书籍
> 前端界面由AI生成
## 📖 项目简介
LifeBook 是一个简单而优雅的生活记录与分享平台，旨在帮助用户收集、管理和随机发现生活中的美好瞬间、开心事和笑话。

## ✨ 功能特点
- **三种类型的书籍**：随机书、开心的事、笑话书
- **用户功能**：随机获取各类书籍的内容
- **管理员功能**：添加、查看和删除页面内容
- **简洁美观的前端界面**：采用现代化的UI设计，支持响应式布局
- **RESTful API**：后端提供完善的API接口

## 🛠️ 技术栈
- **后端**：Go语言 + Gin框架
- **前端**：HTML + CSS + JavaScript
- **依赖管理**：Go Modules

## 🚀 快速开始
### 前置条件
- 已安装 Go 1.24.5 或更高版本
- 基本的命令行操作知识

### 安装步骤
1. **克隆项目**
   ```bash
   git clone https://github.com/yourusername/LifeBook.git
   cd LifeBook
   ```

2. **安装依赖**
   ```bash
   go mod tidy
   ```

3. **运行项目**
   ```bash
   go run .
   ```

4. **访问应用**
   打开浏览器，访问 [http://localhost:8080](http://localhost:8080)

## 🌐 API 文档
### 用户接口
- **获取随机页面**
  - URL: `/api/random`
  - 方法: `GET`
  - 描述: 随机获取一条内容
  - 响应示例: `{"message":"random","page":{"sentence":"这是一条随机内容","index":0}}`

- **获取开心页面**
  - URL: `/api/happy`
  - 方法: `GET`
  - 描述: 随机获取一条开心的事
  - 响应示例: `{"message":"happy","page":{"sentence":"今天很开心","index":1}}`

- **获取笑话页面**
  - URL: `/api/laugh`
  - 方法: `GET`
  - 描述: 随机获取一条笑话
  - 响应示例: `{"message":"laugh","page":{"sentence":"这是一个笑话","index":2}}`

- **健康检查**
  - URL: `/api/health`
  - 方法: `GET`
  - 描述: 检查API是否正常运行
  - 响应示例: `{"status":"ok","message":"LifeBook API is running"}`

### 管理员接口
> 默认管理员密码: `admin123` (实际部署时请修改index.html中的ADMIN_PASSWORD变量)

- **添加页面**
  - URL: `/api/add`
  - 方法: `POST`
  - 描述: 向指定类型的书籍添加新页面
  - 请求体: `{"book":"random","page":"新的内容"}`
  - 响应示例: `{"message":"page added","page":{"book":"random","page":"新的内容"}}`

- **获取所有页面**
  - URL: `/api/all`
  - 方法: `GET`
  - 描述: 获取所有类型书籍的所有页面
  - 响应示例: `{"message":"all pages","books":{"random":[...],"happy":[...],"laugh":[...]}}`

- **删除页面**
  - URL: `/api/delete`
  - 方法: `DELETE`
  - 描述: 删除指定类型书籍中指定索引的页面
  - 请求体: `{"book":"random","index":0}`
  - 响应示例: `{"message":"page deleted"}`

## 📁 项目结构
```
LifeBook/
├── HappyBook.go    # 开心书相关实现
├── LaughBook.go    # 笑话书相关实现
├── RandomBook.go   # 随机书相关实现
├── main.go         # 主程序入口和API路由
├── go.mod          # Go模块定义
├── go.sum          # 依赖版本锁定
├── index.html      # 前端页面
└── README.md       # 项目说明文档
```

## 📖 使用说明
### 用户使用
1. 打开应用首页
2. 点击相应的按钮（随机信息、开心的事、今日笑话）
3. 系统会随机展示一条对应的内容

### 管理员使用
1. 点击页面右上角的"管理员入口"按钮
2. 输入管理员密码（默认: admin123）
3. 成功登录后，您将看到管理员面板
4. 在管理员面板中，您可以：
   - 添加新页面内容
   - 查看各类书籍的内容（最多显示5条）
   - 删除不需要的页面内容
   - 点击"退出登录"按钮返回普通用户模式

## 🔒 安全提示
- 本项目仅提供简单的密码验证，不适用于生产环境
- 实际部署时，请修改前端代码中的管理员密码
- 建议在生产环境中添加更完善的认证和授权机制

## 🤝 贡献指南
欢迎提交Issue或Pull Request来改进这个项目。

## 📝 许可证
本项目采用MIT许可证。

## 🌟 致谢
感谢所有为这个项目做出贡献的开发者和用户！