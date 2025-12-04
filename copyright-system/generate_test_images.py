#!/usr/bin/env python3
"""
测试图片生成脚本
用于生成各种规格的测试图片以进行黑盒测试
"""

import os
from PIL import Image, ImageDraw, ImageFont
import random

# 测试图片目录
OUTPUT_DIR = "test-images"

def ensure_dir(path):
    """确保目录存在"""
    os.makedirs(path, exist_ok=True)

def create_test_image(width, height, filename, text=None, color=None):
    """创建测试图片"""
    if color is None:
        # 生成随机颜色
        color = (random.randint(50, 200), random.randint(50, 200), random.randint(50, 200))
    
    # 创建图片
    img = Image.new('RGB', (width, height), color)
    draw = ImageDraw.Draw(img)
    
    # 添加一些随机图形使图片更丰富
    for _ in range(10):
        x1 = random.randint(0, width)
        y1 = random.randint(0, height)
        x2 = random.randint(0, width)
        y2 = random.randint(0, height)
        shape_color = (random.randint(0, 255), random.randint(0, 255), random.randint(0, 255))
        draw.rectangle([min(x1,x2), min(y1,y2), max(x1,x2), max(y1,y2)], fill=shape_color)
    
    # 添加文字
    if text:
        try:
            font = ImageFont.truetype("/System/Library/Fonts/PingFang.ttc", min(width, height) // 10)
        except:
            font = ImageFont.load_default()
        
        # 计算文字位置（居中）
        bbox = draw.textbbox((0, 0), text, font=font)
        text_width = bbox[2] - bbox[0]
        text_height = bbox[3] - bbox[1]
        x = (width - text_width) // 2
        y = (height - text_height) // 2
        
        # 添加文字背景
        draw.rectangle([x-10, y-10, x+text_width+10, y+text_height+10], fill=(255, 255, 255, 200))
        draw.text((x, y), text, fill=(0, 0, 0), font=font)
    
    # 保存图片
    filepath = os.path.join(OUTPUT_DIR, filename)
    img.save(filepath, quality=95)
    print(f"Created: {filepath} ({width}x{height})")
    return filepath

def create_similar_image(source_path, output_filename, modification_level=0.1):
    """创建与源图片相似的图片（轻微修改）"""
    img = Image.open(source_path)
    draw = ImageDraw.Draw(img)
    
    width, height = img.size
    
    # 轻微修改：添加少量噪点或小图形
    num_modifications = int(10 * modification_level)
    for _ in range(num_modifications):
        x = random.randint(0, width-10)
        y = random.randint(0, height-10)
        color = (random.randint(0, 255), random.randint(0, 255), random.randint(0, 255))
        draw.ellipse([x, y, x+5, y+5], fill=color)
    
    filepath = os.path.join(OUTPUT_DIR, output_filename)
    img.save(filepath, quality=95)
    print(f"Created similar: {filepath}")
    return filepath

def main():
    ensure_dir(OUTPUT_DIR)
    
    print("=" * 50)
    print("生成测试图片")
    print("=" * 50)
    
    # 1. 有效图片 - 高分辨率
    create_test_image(1920, 1080, "test_valid_1920x1080.jpg", "测试图片 1920x1080", (100, 150, 200))
    
    # 2. 边界值测试 - 刚好满足要求
    create_test_image(800, 600, "test_boundary_800x600.png", "边界 800x600", (150, 200, 100))
    
    # 3. 边界值测试 - 宽度边界
    create_test_image(800, 800, "test_boundary_800x800.png", "边界 800x800", (200, 150, 100))
    
    # 4. 边界值测试 - 宽度不足
    create_test_image(799, 600, "test_invalid_799x600.png", "无效 799x600", (200, 100, 100))
    
    # 5. 边界值测试 - 高度不足
    create_test_image(800, 599, "test_invalid_800x599.png", "无效 800x599", (200, 100, 150))
    
    # 6. 无效等价类 - 分辨率过小
    create_test_image(100, 100, "test_invalid_100x100.png", "小", (150, 100, 200))
    
    # 7. GIF格式测试
    create_test_image(1000, 800, "test_valid.gif", "GIF 1000x800", (100, 200, 150))
    
    # 8. 用于重复检测的原始图片
    original_path = create_test_image(1920, 1080, "test_original.jpg", "原始作品", (80, 120, 180))
    
    # 9. 完全相同的副本（用于测试重复检测）
    import shutil
    duplicate_path = os.path.join(OUTPUT_DIR, "test_duplicate.jpg")
    shutil.copy(original_path, duplicate_path)
    print(f"Created duplicate: {duplicate_path}")
    
    # 10. 相似图片（轻微修改）
    create_similar_image(original_path, "test_similar.jpg", 0.05)
    
    # 11. 完全不同的图片
    create_test_image(1920, 1080, "test_different.jpg", "不同作品", (50, 80, 120))
    
    # 12. 额外的不同作品（用于测试多作品场景）
    create_test_image(1024, 768, "test_painting1.jpg", "山水画", (70, 130, 90))
    create_test_image(1280, 720, "test_painting2.jpg", "油画作品", (180, 100, 80))
    create_test_image(1600, 900, "test_painting3.jpg", "数字艺术", (60, 100, 180))
    
    print("=" * 50)
    print("测试图片生成完成！")
    print(f"图片保存在: {os.path.abspath(OUTPUT_DIR)}")
    print("=" * 50)

if __name__ == "__main__":
    main()
