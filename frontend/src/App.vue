<template>
  <div id="app">
    <el-container>
      <!-- 头部 -->
      <el-header class="header">
        <h1>绘画版权登记系统</h1>
        <div class="header-actions">
          <el-button type="primary" circle>
            <el-icon><User /></el-icon>
          </el-button>
          <el-button text @click="handleLogout">退出</el-button>
        </div>
      </el-header>

      <!-- 主内容区 -->
      <el-main class="main-content">
        <div class="container">
          <!-- 步骤1：上传图片 -->
          <div v-if="currentStep === 1" class="step-container step-1">
            <div class="center-wrapper">
              <div class="upload-area" @drop.prevent="handleDrop" @dragover.prevent>
                <el-upload
                  ref="uploadRef"
                  class="upload-wrapper"
                  :auto-upload="false"
                  :show-file-list="false"
                  :on-change="handleFileChange"
                  accept="image/jpeg,image/png,image/bmp"
                >
                  <div class="upload-content">
                    <el-icon class="upload-icon"><Folder /></el-icon>
                    <p class="upload-text">拖拽图片到此处</p>
                    <p class="upload-subtext">或点击上传</p>
                    <p class="upload-hint">支持格式: JPG, PNG, BMP</p>
                    <p class="upload-hint">最低分辨率: 800×600</p>
                    <p class="upload-hint">最大文件: 10MB</p>
                    <el-button type="primary" class="upload-button">点击选择文件</el-button>
                  </div>
                </el-upload>
              </div>

              <!-- 步骤指示器 -->
              <div class="steps">
                <div class="step active">
                  <div class="step-number">1</div>
                  <div class="step-text">上传图片</div>
                </div>
                <div class="step-line"></div>
                <div class="step">
                  <div class="step-number">2</div>
                  <div class="step-text">填写信息</div>
                </div>
                <div class="step-line"></div>
                <div class="step">
                  <div class="step-number">3</div>
                  <div class="step-text">完成登记</div>
                </div>
              </div>
            </div>
          </div>

          <!-- 步骤2：图片上传成功，显示验证结果 -->
          <div v-if="currentStep === 2" class="step-container step-2">
            <div class="preview-container">
              <div class="preview-left">
                <img :src="previewImage" class="preview-image" />
                <p class="image-dimension">{{ uploadedData.width }}×{{ uploadedData.height }}</p>
              </div>

              <div class="preview-right">
                <div v-if="uploadedData.meetsRequirement" class="success-info">
                  <el-icon class="success-icon"><CircleCheck /></el-icon>
                  <h3>图片上传成功</h3>
                  <div class="file-info">
                    <p><strong>文件信息：</strong></p>
                    <p>• 文件名：{{ fileName }}</p>
                    <p>• 大小：{{ fileSize }}</p>
                    <p>• 分辨率：{{ uploadedData.width }}×{{ uploadedData.height }} <el-icon color="green"><Check /></el-icon></p>
                    <p>• 格式：{{ fileFormat }} <el-icon color="green"><Check /></el-icon></p>
                  </div>
                  <el-button type="text" @click="resetUpload">重新上传</el-button>
                </div>

                <div v-else class="warning-info">
                  <el-icon class="warning-icon"><Warning /></el-icon>
                  <h3>分辨率不符合要求</h3>
                  <div class="warning-detail">
                    <p>当前分辨率：{{ uploadedData.width }}×{{ uploadedData.height }}</p>
                    <p>最低要求：800×600</p>
                  </div>
                  <p class="warning-suggestion"><strong>建议：</strong></p>
                  <p>• 使用高分辨率扫描仪重新扫描</p>
                  <p>• 使用更高像素的相机拍摄</p>
                  <p>• 确保原图未经过缩</p>
                  <el-button type="primary" @click="resetUpload">重新上传</el-button>
                </div>
              </div>
            </div>

            <!-- 步骤指示器 -->
            <div class="steps">
              <div class="step completed">
                <div class="step-number"><el-icon><Check /></el-icon></div>
                <div class="step-text">上传图片</div>
              </div>
              <div class="step-line"></div>
              <div class="step active">
                <div class="step-number">2</div>
                <div class="step-text">填写信息</div>
              </div>
              <div class="step-line"></div>
              <div class="step">
                <div class="step-number">3</div>
                <div class="step-text">完成登记</div>
              </div>
            </div>

            <div v-if="uploadedData.meetsRequirement" class="action-buttons">
              <el-button @click="goToFillInfo">下一步：填写信息 →</el-button>
            </div>
          </div>

          <!-- 步骤3：填写作品信息 -->
          <div v-if="currentStep === 3" class="step-container step-3">
            <div class="form-container">
              <div class="form-left">
                <img :src="previewImage" class="form-preview-image" />
                <p class="image-dimension">{{ uploadedData.width }}×{{ uploadedData.height }}</p>
              </div>

              <div class="form-right">
                <h3>作品信息填写</h3>
                <el-form :model="formData" :rules="formRules" ref="formRef" label-width="100px">
                  <el-form-item label="作品标题" prop="title">
                    <el-input v-model="formData.title" placeholder="请输入作品标题" />
                  </el-form-item>

                  <el-form-item label="作者姓名" prop="author">
                    <el-input v-model="formData.author" placeholder="请输入作者姓名" />
                  </el-form-item>

                  <el-form-item label="创作时间" prop="createdAt">
                    <el-date-picker
                      v-model="formData.createdAt"
                      type="date"
                      placeholder="yyyy/mm/日"
                      format="YYYY/MM/DD"
                      value-format="YYYY-MM-DD"
                      style="width: 100%"
                    />
                  </el-form-item>

                  <el-form-item label="作品类型" prop="artworkType">
                    <el-select v-model="formData.artworkType" placeholder="请选择类型" style="width: 100%">
                      <el-option label="水彩画" value="水彩画" />
                      <el-option label="油画" value="油画" />
                      <el-option label="素描" value="素描" />
                      <el-option label="国画" value="国画" />
                      <el-option label="水粉画" value="水粉画" />
                      <el-option label="版画" value="版画" />
                      <el-option label="其他" value="其他" />
                    </el-select>
                  </el-form-item>

                  <el-form-item label="联系电话" prop="phone">
                    <el-input v-model="formData.phone" placeholder="请输入11位手机号" maxlength="11" />
                  </el-form-item>

                  <el-form-item label="作品描述" prop="description">
                    <el-input
                      v-model="formData.description"
                      type="textarea"
                      :rows="4"
                      placeholder="请简要描述作品的创作背景、风格等信息"
                    />
                  </el-form-item>
                </el-form>

                <div class="form-actions">
                  <el-button @click="goBackToUpload">← 上一步</el-button>
                  <el-button type="primary" @click="submitRegistration" :loading="submitting">提交登记 →</el-button>
                </div>
              </div>
            </div>

            <!-- 步骤指示器 -->
            <div class="steps">
              <div class="step completed">
                <div class="step-number"><el-icon><Check /></el-icon></div>
                <div class="step-text">上传图片</div>
              </div>
              <div class="step-line"></div>
              <div class="step completed">
                <div class="step-number"><el-icon><Check /></el-icon></div>
                <div class="step-text">填写信息</div>
              </div>
              <div class="step-line"></div>
              <div class="step active">
                <div class="step-number">3</div>
                <div class="step-text">完成登记</div>
              </div>
            </div>
          </div>

          <!-- 步骤4：处理中 -->
          <div v-if="currentStep === 4" class="step-container">
            <div class="processing-container">
              <h2>正在处理版权登记...</h2>
              <div class="loading-wrapper">
                <el-icon class="loading-icon"><Loading /></el-icon>
              </div>
              <div class="processing-steps">
                <p><el-icon color="green"><Check /></el-icon> 上传图片完成</p>
                <p><el-icon color="green"><Check /></el-icon> 生成特征值完成</p>
                <p><el-icon class="processing"><Loading /></el-icon> 相似度检测中...</p>
              </div>
              <p class="processing-hint">预计剩余时间: 5秒</p>
            </div>
          </div>

          <!-- 步骤5：登记成功 -->
          <div v-if="currentStep === 5" class="step-container">
            <div class="success-container">
              <div class="success-icon-wrapper">
                <el-icon class="big-success-icon"><CircleCheck /></el-icon>
              </div>
              <h2>版权登记成功！</h2>

              <div class="registration-info">
                <h3>登记信息</h3>
                <el-descriptions :column="1" border>
                  <el-descriptions-item label="登记编号">{{ registrationResult.registrationId }}</el-descriptions-item>
                  <el-descriptions-item label="作品标题">{{ registrationResult.artwork.title }}</el-descriptions-item>
                  <el-descriptions-item label="作者姓名">{{ registrationResult.artwork.author }}</el-descriptions-item>
                  <el-descriptions-item label="登记时间">{{ formatDate(registrationResult.artwork.registeredAt) }}</el-descriptions-item>
                  <el-descriptions-item label="作品类型">{{ registrationResult.artwork.artworkType }}</el-descriptions-item>
                  <el-descriptions-item label="特征值">{{ registrationResult.artwork.imageHash.substring(0, 16) }}...</el-descriptions-item>
                </el-descriptions>
              </div>

              <div class="success-actions">
                <el-button type="primary">下载登记证书</el-button>
                <el-button>查看详情</el-button>
              </div>

              <div class="bottom-actions">
                <el-button text @click="goToHome">返回首页</el-button>
                <el-button type="primary" @click="resetAll">继续登记</el-button>
              </div>
            </div>
          </div>

          <!-- 步骤6：登记失败（作品重复） -->
          <div v-if="currentStep === 6" class="step-container">
            <div class="failure-container">
              <div class="failure-icon-wrapper">
                <el-icon class="big-warning-icon"><WarningFilled /></el-icon>
              </div>
              <h2>登记失败: 作品重复</h2>

              <div class="similarity-notice">
                <p>检测到您上传的作品与已登记作品相似度过高（<strong>相似度: {{ registrationResult.similarity.toFixed(0) }}%</strong>）</p>
              </div>

              <div class="comparison-container">
                <div class="comparison-item">
                  <h4>您的作品</h4>
                  <img :src="previewImage" class="comparison-image" />
                  <div class="comparison-details">
                    <p><strong>标题：</strong>{{ formData.title }}</p>
                    <p><strong>作者：</strong>{{ formData.author }}</p>
                    <p><strong>提交时间：</strong>{{ currentDate }}</p>
                    <p><strong>分辨率：</strong>{{ uploadedData.width }}×{{ uploadedData.height }}</p>
                  </div>
                </div>

                <div class="comparison-item highlighted">
                  <h4>已登记的相似作品</h4>
                  <img :src="`/uploads/${registrationResult.similarArtwork.imagePath}`" class="comparison-image" />
                  <div class="comparison-details">
                    <p><strong>标题：</strong>{{ registrationResult.similarArtwork.title }}</p>
                    <p><strong>作者：</strong>{{ registrationResult.similarArtwork.author }}</p>
                    <p><strong>登记时间：</strong>{{ formatDate(registrationResult.similarArtwork.registeredAt) }}</p>
                    <p><strong>登记编号：</strong><el-link type="primary">{{ registrationResult.similarArtwork.registrationID }}</el-link></p>
                    <p><strong>版权人：</strong>{{ registrationResult.similarArtwork.author }}</p>
                  </div>
                </div>
              </div>

              <div class="failure-suggestion">
                <h4>说明：</h4>
                <ul>
                  <li>该作品已被他人登记版权，无法重复登记</li>
                  <li>如有异议，请联系客服进行版权争议申诉</li>
                  <li>我们仅在21个工作日内答复您的申诉</li>
                </ul>
              </div>

              <div class="failure-actions">
                <el-button>联系客服</el-button>
                <el-button type="primary" @click="handleAppeal">提起申诉</el-button>
                <el-button text @click="goToHome">返回首页</el-button>
              </div>
            </div>
          </div>
        </div>
      </el-main>
    </el-container>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { uploadImage, registerArtwork } from './api/artwork'
import {
  User, Folder, CircleCheck, Check, Warning, Loading,
  WarningFilled
} from '@element-plus/icons-vue'

// 当前步骤
const currentStep = ref(1)

// 上传相关
const uploadRef = ref(null)
const previewImage = ref('')
const fileName = ref('')
const fileSize = ref('')
const fileFormat = ref('')
const uploadedData = ref({})

// 表单相关
const formRef = ref(null)
const formData = ref({
  title: '',
  author: '',
  createdAt: '',
  artworkType: '',
  phone: '',
  description: ''
})

const formRules = {
  title: [{ required: true, message: '请输入作品标题', trigger: 'blur' }],
  author: [{ required: true, message: '请输入作者姓名', trigger: 'blur' }],
  createdAt: [{ required: true, message: '请选择创作时间', trigger: 'change' }],
  artworkType: [{ required: true, message: '请选择作品类型', trigger: 'change' }],
  phone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ]
}

// 登记结果
const registrationResult = ref({})
const submitting = ref(false)

// 当前日期
const currentDate = computed(() => {
  return new Date().toLocaleString('zh-CN')
})

// 处理文件选择
const handleFileChange = async (file) => {
  const rawFile = file.raw

  // 检查文件大小 (10MB)
  if (rawFile.size > 10 * 1024 * 1024) {
    ElMessage.error('文件大小不能超过10MB')
    return
  }

  // 保存文件信息
  fileName.value = rawFile.name
  fileSize.value = (rawFile.size / 1024 / 1024).toFixed(2) + ' MB'
  fileFormat.value = rawFile.type.split('/')[1].toUpperCase()

  // 读取文件为Base64
  const reader = new FileReader()
  reader.onload = async (e) => {
    previewImage.value = e.target.result

    try {
      // 上传到后端
      const response = await uploadImage(e.target.result)

      if (response.data.success) {
        uploadedData.value = response.data
        currentStep.value = 2
      } else {
        ElMessage.error(response.data.message)
      }
    } catch (error) {
      console.error('上传失败:', error)
      ElMessage.error('上传失败，请重试')
    }
  }
  reader.readAsDataURL(rawFile)
}

// 处理拖放
const handleDrop = (e) => {
  const files = e.dataTransfer.files
  if (files.length > 0) {
    handleFileChange({ raw: files[0] })
  }
}

// 重置上传
const resetUpload = () => {
  currentStep.value = 1
  previewImage.value = ''
  uploadedData.value = {}
}

// 前往填写信息
const goToFillInfo = () => {
  currentStep.value = 3
}

// 返回上传
const goBackToUpload = () => {
  currentStep.value = 2
}

// 提交登记
const submitRegistration = async () => {
  const valid = await formRef.value.validate()
  if (!valid) return

  submitting.value = true
  currentStep.value = 4

  try {
    const requestData = {
      ...formData.value,
      imagePath: uploadedData.value.imagePath,
      imageHash: uploadedData.value.hash,
      width: uploadedData.value.width,
      height: uploadedData.value.height
    }

    const response = await registerArtwork(requestData)

    // 模拟处理延迟
    setTimeout(() => {
      submitting.value = false
      registrationResult.value = response.data

      if (response.data.success) {
        currentStep.value = 5
      } else {
        currentStep.value = 6
      }
    }, 3000)
  } catch (error) {
    console.error('登记失败:', error)
    submitting.value = false
    ElMessage.error('登记失败，请重试')
    currentStep.value = 3
  }
}

// 格式化日期
const formatDate = (dateString) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

// 重置所有状态
const resetAll = () => {
  currentStep.value = 1
  previewImage.value = ''
  uploadedData.value = {}
  formData.value = {
    title: '',
    author: '',
    createdAt: '',
    artworkType: '',
    phone: '',
    description: ''
  }
  registrationResult.value = {}
}

// 返回首页
const goToHome = () => {
  resetAll()
}

// 处理申诉
const handleAppeal = () => {
  ElMessageBox.alert('申诉功能正在开发中，请联系客服处理', '提示', {
    confirmButtonText: '确定'
  })
}

// 退出登录
const handleLogout = () => {
  ElMessageBox.confirm('确定要退出登录吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    ElMessage.success('已退出登录')
  })
}
</script>

<style scoped>
#app {
  font-family: 'Microsoft YaHei', Arial, sans-serif;
  min-height: 100vh;
  background: #f5f7fa;
}

.header {
  background: white;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 40px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.08);
}

.header h1 {
  margin: 0;
  font-size: 20px;
  color: #303133;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.main-content {
  padding: 40px 20px;
}

.container {
  max-width: 1200px;
  width: calc(100% - 40px);
  margin: 0 auto;
  background: white;
  border-radius: 8px;
  padding: 40px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}

.step-container {
  min-height: 500px;
  padding: 40px 0;
}

/* 步骤1特殊样式 - 居中布局 */
.step-container.step-1 {
  min-height: 600px;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 0;
}

.center-wrapper {
  width: 100%;
  max-width: 800px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 50px;
}

/* 上传区域样式 */
.upload-area {
  width: 100%;
}

.upload-wrapper {
  width: 100%;
}

.upload-wrapper :deep(.el-upload) {
  width: 100%;
  display: block;
}

.upload-wrapper :deep(.el-upload-dragger) {
  width: 100%;
  padding: 0;
  border: none;
  background: transparent;
}

.upload-content {
  width: 100%;
  border: 2px dashed #dcdfe6;
  border-radius: 8px;
  padding: 100px 60px;
  text-align: center;
  transition: all 0.3s;
  min-height: 450px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  box-sizing: border-box;
}

.upload-content:hover {
  border-color: #409eff;
}

.upload-icon {
  font-size: 80px;
  color: #ffc107;
  margin-bottom: 20px;
}

.upload-text {
  font-size: 18px;
  color: #303133;
  margin: 10px 0;
}

.upload-subtext {
  font-size: 14px;
  color: #909399;
  margin: 5px 0;
}

.upload-hint {
  font-size: 12px;
  color: #c0c4cc;
  margin: 3px 0;
}

.upload-button {
  margin-top: 20px;
}

/* 步骤指示器 */
.steps {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 20px;
  margin: 40px 0;
}

.step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.step-number {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: #e4e7ed;
  color: #909399;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  font-size: 18px;
}

.step.active .step-number {
  background: #409eff;
  color: white;
}

.step.completed .step-number {
  background: #67c23a;
  color: white;
}

.step-text {
  font-size: 14px;
  color: #606266;
}

.step-line {
  width: 100px;
  height: 2px;
  background: #e4e7ed;
  margin-bottom: 30px;
}

/* 预览容器 */
.preview-container {
  display: flex;
  gap: 40px;
  margin-bottom: 60px;
}

.preview-left {
  flex: 1;
  text-align: center;
}

.preview-image {
  max-width: 100%;
  max-height: 400px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.image-dimension {
  margin-top: 10px;
  font-size: 14px;
  color: #909399;
}

.preview-right {
  flex: 1;
}

.success-info, .warning-info {
  padding: 30px;
  border-radius: 8px;
}

.success-info {
  background: #f0f9ff;
  border: 1px solid #b3d8ff;
}

.warning-info {
  background: #fef0f0;
  border: 1px solid #fbc4c4;
}

.success-icon {
  font-size: 48px;
  color: #67c23a;
}

.warning-icon {
  font-size: 48px;
  color: #e6a23c;
}

.file-info, .warning-detail {
  margin: 20px 0;
}

.file-info p, .warning-detail p {
  margin: 8px 0;
  color: #606266;
}

.warning-suggestion {
  margin-top: 20px;
  font-weight: bold;
}

.action-buttons {
  text-align: center;
  margin-top: 30px;
}

/* 表单容器 */
.form-container {
  display: flex;
  gap: 40px;
  margin-bottom: 60px;
}

.form-left {
  flex: 0 0 300px;
  text-align: center;
}

.form-preview-image {
  width: 100%;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.form-right {
  flex: 1;
}

.form-right h3 {
  margin-bottom: 30px;
  color: #303133;
}

.form-actions {
  display: flex;
  justify-content: space-between;
  margin-top: 30px;
}

/* 处理中样式 */
.processing-container {
  text-align: center;
  padding: 60px 0;
}

.processing-container h2 {
  color: #303133;
  margin-bottom: 40px;
}

.loading-wrapper {
  margin: 40px 0;
}

.loading-icon {
  font-size: 80px;
  color: #409eff;
  animation: rotate 2s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.processing-steps {
  text-align: left;
  max-width: 400px;
  margin: 40px auto;
}

.processing-steps p {
  margin: 15px 0;
  font-size: 16px;
  display: flex;
  align-items: center;
  gap: 10px;
}

.processing-hint {
  color: #909399;
  margin-top: 30px;
}

/* 成功容器 */
.success-container {
  text-align: center;
  padding: 40px 0;
}

.success-icon-wrapper {
  margin-bottom: 30px;
}

.big-success-icon {
  font-size: 100px;
  color: #67c23a;
}

.success-container h2 {
  color: #303133;
  margin-bottom: 40px;
}

.registration-info {
  max-width: 600px;
  margin: 40px auto;
  text-align: left;
}

.registration-info h3 {
  margin-bottom: 20px;
  color: #303133;
}

.success-actions {
  margin: 40px 0;
  display: flex;
  justify-content: center;
  gap: 20px;
}

.bottom-actions {
  margin-top: 40px;
  display: flex;
  justify-content: center;
  gap: 20px;
}

/* 失败容器 */
.failure-container {
  padding: 40px 0;
}

.failure-icon-wrapper {
  text-align: center;
  margin-bottom: 30px;
}

.big-warning-icon {
  font-size: 100px;
  color: #e6a23c;
}

.failure-container h2 {
  text-align: center;
  color: #303133;
  margin-bottom: 30px;
}

.similarity-notice {
  background: #fff7e6;
  border: 1px solid #ffd591;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  margin-bottom: 40px;
}

.comparison-container {
  display: flex;
  gap: 30px;
  margin: 40px 0;
}

.comparison-item {
  flex: 1;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 20px;
}

.comparison-item.highlighted {
  border-color: #ffd591;
  background: #fff7e6;
}

.comparison-item h4 {
  text-align: center;
  margin-bottom: 20px;
  color: #303133;
}

.comparison-image {
  width: 100%;
  border-radius: 8px;
  margin-bottom: 20px;
}

.comparison-details p {
  margin: 10px 0;
  color: #606266;
}

.failure-suggestion {
  background: #f4f4f5;
  border-radius: 8px;
  padding: 20px;
  margin: 30px 0;
}

.failure-suggestion h4 {
  margin-bottom: 15px;
  color: #303133;
}

.failure-suggestion ul {
  margin: 0;
  padding-left: 20px;
}

.failure-suggestion li {
  margin: 8px 0;
  color: #606266;
}

.failure-actions {
  text-align: center;
  margin-top: 40px;
  display: flex;
  justify-content: center;
  gap: 15px;
}
</style>
