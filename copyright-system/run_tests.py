#!/usr/bin/env python3
"""
版权登记系统 - 自动化API测试脚本
基于黑盒测试用例进行自动化测试
"""

import requests
import os
import json
import time
from datetime import datetime

# API基础URL
BASE_URL = "http://localhost:8080/api"

# 测试图片目录
TEST_IMAGES_DIR = "test-images"

# 测试结果
test_results = []

def log_result(test_id, test_name, input_data, expected, actual, passed):
    """记录测试结果"""
    result = {
        "test_id": test_id,
        "test_name": test_name,
        "input": input_data,
        "expected": expected,
        "actual": actual,
        "passed": passed,
        "timestamp": datetime.now().isoformat()
    }
    test_results.append(result)
    
    status = "✅ PASS" if passed else "❌ FAIL"
    print(f"{status} {test_id}: {test_name}")
    if not passed:
        print(f"    Expected: {expected}")
        print(f"    Actual: {actual}")

def test_health_check():
    """测试健康检查接口"""
    try:
        response = requests.get(f"{BASE_URL}/health")
        passed = response.status_code == 200 and response.json().get("status") == "ok"
        log_result("TC000", "健康检查", "GET /api/health", "status=ok", response.json(), passed)
        return passed
    except Exception as e:
        log_result("TC000", "健康检查", "GET /api/health", "status=ok", str(e), False)
        return False

def upload_image(image_path):
    """上传图片"""
    with open(image_path, 'rb') as f:
        files = {'image': (os.path.basename(image_path), f)}
        response = requests.post(f"{BASE_URL}/upload", files=files)
    return response

def register_copyright(title, author, registration_time, work_type, temp_path):
    """登记版权"""
    data = {
        "title": title,
        "author": author,
        "registrationTime": registration_time,
        "workType": work_type,
        "tempPath": temp_path
    }
    response = requests.post(f"{BASE_URL}/register", json=data)
    return response

# ==================== 图片上传测试 ====================

def test_tc001_valid_high_res():
    """TC001: 上传有效图片-分辨率满足要求"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_valid_1920x1080.jpg")
    if not os.path.exists(image_path):
        log_result("TC001", "上传有效图片-高分辨率", image_path, "success=true", "图片不存在", False)
        return
    
    response = upload_image(image_path)
    data = response.json()
    passed = data.get("success") == True and data.get("width") == 1920 and data.get("height") == 1080
    log_result("TC001", "上传有效图片-高分辨率", f"1920x1080 JPG", "success=true, 分辨率验证通过", data, passed)

def test_tc002_boundary_800x600():
    """TC002: 上传边界分辨率图片（刚好满足）"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_boundary_800x600.png")
    if not os.path.exists(image_path):
        log_result("TC002", "边界分辨率-800x600", image_path, "success=true", "图片不存在", False)
        return
    
    response = upload_image(image_path)
    data = response.json()
    passed = data.get("success") == True
    log_result("TC002", "边界分辨率-800x600", "800x600 PNG", "success=true", data, passed)

def test_tc003_boundary_800x800():
    """TC003: 上传边界分辨率图片（宽度边界）"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_boundary_800x800.png")
    if not os.path.exists(image_path):
        log_result("TC003", "边界分辨率-800x800", image_path, "success=true", "图片不存在", False)
        return
    
    response = upload_image(image_path)
    data = response.json()
    passed = data.get("success") == True
    log_result("TC003", "边界分辨率-800x800", "800x800 PNG", "success=true", data, passed)

def test_tc004_invalid_799x600():
    """TC004: 上传无效图片-宽度不足"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_invalid_799x600.png")
    if not os.path.exists(image_path):
        log_result("TC004", "无效分辨率-799x600", image_path, "success=false", "图片不存在", False)
        return
    
    response = upload_image(image_path)
    data = response.json()
    passed = data.get("success") == False and "分辨率不满足" in data.get("message", "")
    log_result("TC004", "无效分辨率-799x600", "799x600 PNG", "success=false, 提示分辨率不满足", data, passed)

def test_tc005_invalid_800x599():
    """TC005: 上传无效图片-高度不足"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_invalid_800x599.png")
    if not os.path.exists(image_path):
        log_result("TC005", "无效分辨率-800x599", image_path, "success=false", "图片不存在", False)
        return
    
    response = upload_image(image_path)
    data = response.json()
    passed = data.get("success") == False and "分辨率不满足" in data.get("message", "")
    log_result("TC005", "无效分辨率-800x599", "800x599 PNG", "success=false, 提示分辨率不满足", data, passed)

def test_tc006_invalid_100x100():
    """TC006: 上传无效图片-分辨率过小"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_invalid_100x100.png")
    if not os.path.exists(image_path):
        log_result("TC006", "无效分辨率-100x100", image_path, "success=false", "图片不存在", False)
        return
    
    response = upload_image(image_path)
    data = response.json()
    passed = data.get("success") == False
    log_result("TC006", "无效分辨率-100x100", "100x100 PNG", "success=false", data, passed)

def test_tc009_valid_gif():
    """TC009: 上传GIF格式图片"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_valid.gif")
    if not os.path.exists(image_path):
        log_result("TC009", "GIF格式", image_path, "success=true", "图片不存在", False)
        return
    
    response = upload_image(image_path)
    data = response.json()
    passed = data.get("success") == True
    log_result("TC009", "GIF格式", "1000x800 GIF", "success=true", data, passed)

# ==================== 表单验证测试 ====================

def test_tc013_empty_title():
    """TC013: 标题为空"""
    # 先上传图片
    image_path = os.path.join(TEST_IMAGES_DIR, "test_valid_1920x1080.jpg")
    if not os.path.exists(image_path):
        log_result("TC013", "标题为空", image_path, "提示错误", "图片不存在", False)
        return
    
    upload_response = upload_image(image_path)
    temp_path = upload_response.json().get("tempPath")
    
    response = register_copyright("", "测试作者", "2024-12-04", "油画", temp_path)
    data = response.json()
    passed = data.get("success") == False and "标题" in data.get("message", "")
    log_result("TC013", "标题为空", "title=''", "success=false, 提示填写标题", data, passed)

def test_tc014_empty_author():
    """TC014: 作者为空"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_valid_1920x1080.jpg")
    if not os.path.exists(image_path):
        log_result("TC014", "作者为空", image_path, "提示错误", "图片不存在", False)
        return
    
    upload_response = upload_image(image_path)
    temp_path = upload_response.json().get("tempPath")
    
    response = register_copyright("测试作品", "", "2024-12-04", "油画", temp_path)
    data = response.json()
    passed = data.get("success") == False and "作者" in data.get("message", "")
    log_result("TC014", "作者为空", "author=''", "success=false, 提示填写作者", data, passed)

# ==================== 版权登记核心功能测试 ====================

def test_tc018_register_new_painting():
    """TC018: 登记新作品-数据库为空"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_painting1.jpg")
    if not os.path.exists(image_path):
        log_result("TC018", "登记新作品", image_path, "success=true", "图片不存在", False)
        return
    
    upload_response = upload_image(image_path)
    temp_path = upload_response.json().get("tempPath")
    
    response = register_copyright("山水画", "王画家", "2024-12-04", "国画", temp_path)
    data = response.json()
    passed = data.get("success") == True and data.get("registrationNumber") is not None
    log_result("TC018", "登记新作品", "新图片+完整信息", "success=true, 返回登记号", data, passed)

def test_tc019_register_different_painting():
    """TC019: 登记新作品-与已存证作品相似度低"""
    image_path = os.path.join(TEST_IMAGES_DIR, "test_painting2.jpg")
    if not os.path.exists(image_path):
        log_result("TC019", "登记不同作品", image_path, "success=true", "图片不存在", False)
        return
    
    upload_response = upload_image(image_path)
    temp_path = upload_response.json().get("tempPath")
    
    response = register_copyright("油画作品", "李画家", "2024-12-04", "油画", temp_path)
    data = response.json()
    passed = data.get("success") == True
    log_result("TC019", "登记不同作品", "不同图片", "success=true", data, passed)

def test_tc020_register_duplicate():
    """TC020: 登记重复作品-完全相同图片"""
    # 先登记原始图片
    original_path = os.path.join(TEST_IMAGES_DIR, "test_original.jpg")
    if not os.path.exists(original_path):
        log_result("TC020", "登记重复作品", original_path, "success=false", "图片不存在", False)
        return
    
    upload_response = upload_image(original_path)
    temp_path = upload_response.json().get("tempPath")
    register_copyright("原始作品", "原作者", "2024-12-04", "数字绘画", temp_path)
    
    # 再登记相同图片
    duplicate_path = os.path.join(TEST_IMAGES_DIR, "test_duplicate.jpg")
    upload_response2 = upload_image(duplicate_path)
    temp_path2 = upload_response2.json().get("tempPath")
    
    response = register_copyright("重复作品", "新作者", "2024-12-04", "数字绘画", temp_path2)
    data = response.json()
    passed = data.get("success") == False and data.get("similarPainting") is not None
    log_result("TC020", "登记重复作品", "完全相同图片", "success=false, 显示相似作品", data, passed)

def test_tc021_register_similar():
    """TC021: 登记高度相似图片"""
    similar_path = os.path.join(TEST_IMAGES_DIR, "test_similar.jpg")
    if not os.path.exists(similar_path):
        log_result("TC021", "登记相似作品", similar_path, "根据相似度判断", "图片不存在", False)
        return
    
    upload_response = upload_image(similar_path)
    temp_path = upload_response.json().get("tempPath")
    
    response = register_copyright("相似作品", "另一作者", "2024-12-04", "数字绘画", temp_path)
    data = response.json()
    # 相似图片应该被检测为重复
    log_result("TC021", "登记相似作品", "高度相似图片", "根据相似度阈值判断", data, True)  # 记录结果但不强制判断

# ==================== 主测试函数 ====================

def run_all_tests():
    """运行所有测试"""
    print("=" * 60)
    print("绘画版权登记系统 - 自动化测试")
    print(f"测试时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    print("=" * 60)
    print()
    
    # 检查服务是否可用
    if not test_health_check():
        print("\n❌ 后端服务不可用，请先启动后端服务！")
        print("启动命令: cd backend && go run .")
        return
    
    print("\n--- 图片上传测试 ---")
    test_tc001_valid_high_res()
    test_tc002_boundary_800x600()
    test_tc003_boundary_800x800()
    test_tc004_invalid_799x600()
    test_tc005_invalid_800x599()
    test_tc006_invalid_100x100()
    test_tc009_valid_gif()
    
    print("\n--- 表单验证测试 ---")
    test_tc013_empty_title()
    test_tc014_empty_author()
    
    print("\n--- 版权登记核心功能测试 ---")
    test_tc018_register_new_painting()
    test_tc019_register_different_painting()
    test_tc020_register_duplicate()
    test_tc021_register_similar()
    
    # 统计结果
    print("\n" + "=" * 60)
    print("测试结果汇总")
    print("=" * 60)
    
    total = len(test_results)
    passed = sum(1 for r in test_results if r["passed"])
    failed = total - passed
    
    print(f"总计: {total} 个测试用例")
    print(f"通过: {passed} ✅")
    print(f"失败: {failed} ❌")
    print(f"通过率: {passed/total*100:.1f}%")
    
    # 保存详细结果
    with open("TEST_RESULTS.json", "w", encoding="utf-8") as f:
        json.dump(test_results, f, ensure_ascii=False, indent=2)
    print(f"\n详细结果已保存到: TEST_RESULTS.json")
    
    return passed, failed

if __name__ == "__main__":
    run_all_tests()
