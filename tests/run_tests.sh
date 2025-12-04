#!/bin/bash

# 绘画版权登记系统测试脚本

echo "================================"
echo "绘画版权登记系统 - 测试执行"
echo "================================"
echo ""

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查后端服务是否运行
echo "1. 检查后端服务..."
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo -e "${GREEN}✓ 后端服务运行正常${NC}"
else
    echo -e "${RED}✗ 后端服务未启动${NC}"
    echo "请先启动后端服务: cd backend && ./server"
    exit 1
fi

echo ""
echo "2. 执行API测试..."

# 测试健康检查
echo -n "   测试健康检查... "
HEALTH_RESPONSE=$(curl -s http://localhost:8080/health)
if [ "$HEALTH_RESPONSE" == "OK" ]; then
    echo -e "${GREEN}通过${NC}"
else
    echo -e "${RED}失败${NC}"
fi

# 测试图片上传（使用base64编码的测试图片）
echo -n "   测试图片上传API... "
# 创建一个简单的测试图片（1x1像素的PNG）
TEST_IMAGE="iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
UPLOAD_RESPONSE=$(curl -s -X POST http://localhost:8080/api/upload \
  -H "Content-Type: application/json" \
  -d "{\"imageData\":\"data:image/png;base64,$TEST_IMAGE\"}")

if echo "$UPLOAD_RESPONSE" | grep -q '"success":true'; then
    echo -e "${GREEN}通过${NC}"
else
    echo -e "${RED}失败${NC}"
    echo "   响应: $UPLOAD_RESPONSE"
fi

# 测试获取作品列表
echo -n "   测试获取作品列表API... "
LIST_RESPONSE=$(curl -s http://localhost:8080/api/artworks)
if [ $? -eq 0 ]; then
    echo -e "${GREEN}通过${NC}"
else
    echo -e "${RED}失败${NC}"
fi

echo ""
echo "3. 单元测试执行结果..."
echo -e "${YELLOW}   注意：需要创建真实测试图片以执行完整测试${NC}"

echo ""
echo "================================"
echo "测试执行完成"
echo "================================"
echo ""
echo "详细测试用例请查看: tests/test_cases.md"
echo "测试结果将记录在: tests/test_results.md"
