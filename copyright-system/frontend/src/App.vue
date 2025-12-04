<template>
  <div class="app-container">
    <el-container>
      <el-header>
        <h1>🎨 绘画版权登记系统</h1>
      </el-header>
      <el-main>
        <CopyrightRegistration />
      </el-main>
      <el-footer>
        <p>© 2024 版权登记系统 - 保护您的创作权益</p>
      </el-footer>
    </el-container>
  </div>
</template>

<script setup>
import CopyrightRegistration from './components/CopyrightRegistration.vue'
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', Arial, sans-serif;
  background-color: #f5f7fa;
}

.app-container {
  min-height: 100vh;
}

.el-header {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 80px !important;
}

.el-header h1 {
  font-size: 28px;
  font-weight: 600;
}

.el-main {
  padding: 30px;
  min-height: calc(100vh - 140px);
}

.el-footer {
  background-color: #303133;
  color: #909399;
  text-align: center;
  padding: 20px;
  height: 60px !important;
}
</style>
