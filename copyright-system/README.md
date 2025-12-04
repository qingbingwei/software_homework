# 绘画版权登记系统

基于Go后端 + Vue3+ElementPlus前端的绘画版权登记系统实现。

## 项目结构

```
copyright-system/
├── backend/                    # Go后端
│   ├── main.go                 # 主程序入口
│   ├── go.mod                  # Go模块定义
│   ├── models/                 # 数据模型
│   │   └── models.go           # 对应设计文档的类定义
│   ├── services/               # 业务服务
│   │   ├── feature_extractor.go    # 特征提取器（pHash算法）
│   │   ├── painting_database.go    # 绘画数据库
│   │   └── registration_system.go  # 登记系统核心逻辑
│   └── handlers/               # HTTP处理器
│       └── handlers.go
├── frontend/                   # Vue3前端
│   ├── package.json
│   ├── vite.config.js
│   ├── index.html
│   └── src/
│       ├── main.js
│       ├── App.vue
│       └── components/
│           └── CopyrightRegistration.vue  # 主要界面组件
├── test-images/                # 测试图片目录
├── generate_test_images.py     # 测试图片生成脚本
├── run_tests.py               # 自动化测试脚本
├── TEST_CASES.md              # 测试用例文档
└── README.md                  # 项目说明
```

## 与设计文档的对应关系

### 类图对应

| 设计文档类 | 代码实现 | 说明 |
|-----------|---------|------|
| User | `models.User` | 用户类，包含name和contactInfo属性 |
| Painting | `models.Painting` | 绘画作品类，包含所有属性和checkResolution()方法 |
| CopyrightRegistration | `models.CopyrightRegistration` | 版权登记记录，包含submit/approve/reject方法 |
| RegistrationSystem | `services.RegistrationSystem` | 核心业务逻辑，包含register和isDuplicate方法 |
| FeatureExtractor | `services.FeatureExtractor` | 特征提取器，实现generateFeature方法 |
| PaintingDatabase | `services.PaintingDatabase` | 数据库服务，实现addPainting和findSimilarPainting方法 |

### 顺序图流程对应

1. 用户上传绘画 → `/api/upload` 接口
2. 系统检查分辨率 → `ValidateImage()` 方法
3. 用户填写信息 → 前端表单
4. 系统生成特征值 → `FeatureExtractor.GenerateFeature()` (pHash算法)
5. 与数据库比对 → `PaintingDatabase.FindSimilarPainting()` (汉明距离)
6. 登记成功/拒绝 → `RegistrationSystem.Register()` 返回结果

### 界面原型对应

| 设计文档界面 | 代码实现 | 说明 |
|-------------|---------|------|
| 初始上传界面 | currentStep=0 | 拖拽上传区域 |
| 图片验证成功界面 | 上传成功后提示 | ElMessage提示 |
| 分辨率验证失败界面 | showResolutionError=true | 显示当前分辨率和要求 |
| 作品信息填写界面 | currentStep=1 | 表单+图片预览 |
| 处理中界面 | currentStep=2 | 进度条+状态提示 |
| 登记成功界面 | currentStep=3 & success=true | 显示登记号和详情 |
| 登记失败界面(检测到重复) | currentStep=3 & success=false | 对比显示两张图片 |

## 技术实现

### 哈希生成（pHash算法）

使用 `github.com/corona10/goimagehash` 库实现Perceptual Hash算法：

```go
hash, err := goimagehash.PerceptionHash(img)
```

### 相似度计算（汉明距离）

```go
distance, err := hash1.Distance(hash2)
similarity := 1.0 - float64(distance)/64.0  // 64位哈希
```

### 相似度阈值

- 阈值设为90%（汉明距离≤6）
- 相似度≥90%认为是重复作品，拒绝登记

## 快速开始

### 1. 启动后端

```bash
cd backend
go mod tidy
go run .
```

后端将在 http://localhost:8080 启动

### 2. 启动前端

```bash
cd frontend
npm install
npm run dev
```

前端将在 http://localhost:5173 启动

### 3. 运行测试

```bash
# 生成测试图片
pip install Pillow
python generate_test_images.py

# 运行自动化测试（需要先启动后端）
pip install requests
python run_tests.py
```

## API接口

| 接口 | 方法 | 说明 |
|------|------|------|
| /api/health | GET | 健康检查 |
| /api/upload | POST | 上传图片并验证分辨率 |
| /api/register | POST | 提交版权登记 |
| /api/paintings | GET | 获取所有已登记作品 |
| /api/image/:filename | GET | 获取图片 |

## 设计变更说明

相比原设计文档，实际实现进行了以下调整：

1. **存储方式**：原设计为数据库表，实际使用内存Map+文件存储（简化演示）
2. **用户认证**：原设计有User类，实际实现简化为表单直接提交（无登录）
3. **哈希值存储**：增加了ImageHash对象存储以支持汉明距离计算
4. **API设计**：将上传和登记分为两个独立接口，提升用户体验
5. **进度展示**：增加了处理进度条的模拟展示

## 测试说明

详见 [TEST_CASES.md](./TEST_CASES.md) 文件，包含完整的黑盒测试用例设计。

## 依赖

### 后端依赖
- gin-gonic/gin: Web框架
- corona10/goimagehash: 图像哈希算法
- gin-contrib/cors: CORS支持
- google/uuid: UUID生成

### 前端依赖
- Vue 3
- Element Plus
- Axios
- Vite
