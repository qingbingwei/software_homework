<template>
  <div class="registration-container">
    <!-- 步骤条 -->
    <el-steps :active="currentStep" finish-status="success" align-center class="steps-bar">
      <el-step title="上传绘画" description="选择要登记的绘画作品" />
      <el-step title="填写信息" description="填写作品基本信息" />
      <el-step title="处理中" description="系统正在处理" />
      <el-step title="完成" description="查看登记结果" />
    </el-steps>

    <!-- 步骤1: 上传绘画 - 初始上传界面 -->
    <div v-if="currentStep === 0" class="step-content">
      <el-card class="upload-card">
        <template #header>
          <div class="card-header">
            <span>📤 上传绘画作品</span>
          </div>
        </template>
        
        <el-upload
          class="upload-area"
          drag
          action="#"
          :auto-upload="false"
          :show-file-list="false"
          :on-change="handleFileChange"
          accept=".jpg,.jpeg,.png,.gif"
        >
          <div v-if="!previewUrl" class="upload-placeholder">
            <el-icon class="upload-icon"><upload-filled /></el-icon>
            <div class="el-upload__text">
              将文件拖到此处，或<em>点击上传</em>
            </div>
            <div class="el-upload__tip">
              支持 JPG、PNG、GIF 格式，分辨率至少 800×600
            </div>
          </div>
          <div v-else class="preview-container">
            <img :src="previewUrl" class="preview-image" />
            <div class="preview-info">
              <p>文件名: {{ selectedFile?.name }}</p>
              <p>大小: {{ formatFileSize(selectedFile?.size) }}</p>
            </div>
          </div>
        </el-upload>

        <div class="action-buttons">
          <el-button v-if="previewUrl" @click="clearFile">重新选择</el-button>
          <el-button type="primary" :disabled="!selectedFile" :loading="uploading" @click="uploadImage">
            {{ uploading ? '上传中...' : '上传图片' }}
          </el-button>
        </div>
      </el-card>
    </div>

    <!-- 步骤1.5: 分辨率验证失败界面 -->
    <div v-if="showResolutionError" class="step-content">
      <el-card class="result-card error-card">
        <template #header>
          <div class="card-header error-header">
            <span>❌ 分辨率验证失败</span>
          </div>
        </template>
        
        <el-result icon="error" title="图片分辨率不满足要求">
          <template #sub-title>
            <p>{{ uploadResult?.message }}</p>
            <p class="resolution-info">
              当前分辨率: <strong>{{ uploadResult?.resolution }}</strong>
            </p>
            <p class="resolution-info">
              最低要求: <strong>800 × 600</strong>
            </p>
          </template>
          <template #extra>
            <el-button type="primary" @click="resetToUpload">重新上传</el-button>
          </template>
        </el-result>
      </el-card>
    </div>

    <!-- 步骤2: 填写信息 - 作品信息填写界面 -->
    <div v-if="currentStep === 1" class="step-content">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-card class="info-card">
            <template #header>
              <div class="card-header">
                <span>📝 填写作品信息</span>
              </div>
            </template>
            
            <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
              <el-form-item label="作品标题" prop="title">
                <el-input v-model="form.title" placeholder="请输入作品标题" />
              </el-form-item>
              
              <el-form-item label="作者姓名" prop="author">
                <el-input v-model="form.author" placeholder="请输入作者姓名" />
              </el-form-item>
              
              <el-form-item label="登记时间" prop="registrationTime">
                <el-date-picker
                  v-model="form.registrationTime"
                  type="date"
                  placeholder="选择日期"
                  format="YYYY-MM-DD"
                  value-format="YYYY-MM-DD"
                  style="width: 100%"
                />
              </el-form-item>
              
              <el-form-item label="作品类型" prop="workType">
                <el-select v-model="form.workType" placeholder="请选择作品类型" style="width: 100%">
                  <el-option label="油画" value="油画" />
                  <el-option label="水彩画" value="水彩画" />
                  <el-option label="素描" value="素描" />
                  <el-option label="数字绘画" value="数字绘画" />
                  <el-option label="国画" value="国画" />
                  <el-option label="版画" value="版画" />
                  <el-option label="其他" value="其他" />
                </el-select>
              </el-form-item>
            </el-form>

            <div class="action-buttons">
              <el-button @click="goBack">上一步</el-button>
              <el-button type="primary" @click="submitRegistration" :loading="processing">
                提交登记
              </el-button>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="12">
          <el-card class="preview-card">
            <template #header>
              <div class="card-header">
                <span>🖼️ 作品预览</span>
              </div>
            </template>
            <div class="image-preview">
              <img :src="previewUrl" />
              <div class="image-info">
                <p><strong>分辨率:</strong> {{ uploadResult?.resolution }}</p>
                <p><strong>验证状态:</strong> <el-tag type="success">通过</el-tag></p>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>

    <!-- 步骤3: 处理中界面 -->
    <div v-if="currentStep === 2" class="step-content">
      <el-card class="processing-card">
        <div class="processing-content">
          <el-icon class="is-loading processing-icon"><loading /></el-icon>
          <h2>正在处理中...</h2>
          <p>系统正在生成特征值并进行相似度比对</p>
          <el-progress :percentage="processingProgress" :stroke-width="10" />
          <p class="processing-step">{{ processingStep }}</p>
        </div>
      </el-card>
    </div>

    <!-- 步骤4: 完成 - 登记成功界面 -->
    <div v-if="currentStep === 3 && registrationResult?.success" class="step-content">
      <el-card class="result-card success-card">
        <template #header>
          <div class="card-header success-header">
            <span>✅ 登记成功</span>
          </div>
        </template>
        
        <el-result icon="success" title="版权登记成功！">
          <template #sub-title>
            <p>您的作品已成功登记到系统中</p>
          </template>
          <template #extra>
            <div class="registration-details">
              <el-descriptions :column="1" border>
                <el-descriptions-item label="登记号">
                  <el-tag type="success" size="large">{{ registrationResult?.registrationNumber }}</el-tag>
                </el-descriptions-item>
                <el-descriptions-item label="作品标题">{{ form.title }}</el-descriptions-item>
                <el-descriptions-item label="作者">{{ form.author }}</el-descriptions-item>
                <el-descriptions-item label="作品类型">{{ form.workType }}</el-descriptions-item>
                <el-descriptions-item label="登记时间">{{ form.registrationTime }}</el-descriptions-item>
                <el-descriptions-item label="特征值">
                  <el-text type="info" truncated>{{ registrationResult?.painting?.featureValue }}</el-text>
                </el-descriptions-item>
              </el-descriptions>
            </div>
            <el-button type="primary" @click="resetAll" class="new-registration-btn">
              进行新的登记
            </el-button>
          </template>
        </el-result>
      </el-card>
    </div>

    <!-- 步骤4: 完成 - 登记失败界面(检测到重复) -->
    <div v-if="currentStep === 3 && !registrationResult?.success" class="step-content">
      <el-card class="result-card error-card">
        <template #header>
          <div class="card-header error-header">
            <span>⚠️ 登记失败 - 检测到重复作品</span>
          </div>
        </template>
        
        <el-result icon="warning" title="版权登记失败">
          <template #sub-title>
            <p>{{ registrationResult?.message }}</p>
          </template>
          <template #extra>
            <div class="comparison-container">
              <el-row :gutter="20">
                <el-col :span="12">
                  <div class="comparison-item">
                    <h3>您提交的作品</h3>
                    <img :src="previewUrl" class="comparison-image" />
                    <p><strong>标题:</strong> {{ form.title }}</p>
                    <p><strong>作者:</strong> {{ form.author }}</p>
                  </div>
                </el-col>
                <el-col :span="12">
                  <div class="comparison-item">
                    <h3>已存证的相似作品</h3>
                    <img 
                      :src="getSimilarImageUrl(registrationResult?.similarPainting)" 
                      class="comparison-image" 
                    />
                    <p><strong>标题:</strong> {{ registrationResult?.similarPainting?.title }}</p>
                    <p><strong>作者:</strong> {{ registrationResult?.similarPainting?.author }}</p>
                  </div>
                </el-col>
              </el-row>
              <div class="similarity-info">
                <el-tag type="danger" size="large">
                  相似度: {{ (registrationResult?.similarityScore * 100).toFixed(2) }}%
                </el-tag>
              </div>
            </div>
            <el-button type="primary" @click="resetAll" class="new-registration-btn">
              返回重新上传
            </el-button>
          </template>
        </el-result>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { UploadFilled, Loading } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

// API基础URL
const API_BASE = '/api'

// 当前步骤
const currentStep = ref(0)

// 上传相关
const selectedFile = ref(null)
const previewUrl = ref('')
const uploading = ref(false)
const uploadResult = ref(null)
const showResolutionError = ref(false)

// 表单相关
const formRef = ref(null)
const form = reactive({
  title: '',
  author: '',
  registrationTime: '',
  workType: ''
})

const rules = {
  title: [{ required: true, message: '请输入作品标题', trigger: 'blur' }],
  author: [{ required: true, message: '请输入作者姓名', trigger: 'blur' }],
  registrationTime: [{ required: true, message: '请选择登记时间', trigger: 'change' }],
  workType: [{ required: true, message: '请选择作品类型', trigger: 'change' }]
}

// 处理相关
const processing = ref(false)
const processingProgress = ref(0)
const processingStep = ref('')

// 结果相关
const registrationResult = ref(null)

// 处理文件选择
const handleFileChange = (file) => {
  selectedFile.value = file.raw
  previewUrl.value = URL.createObjectURL(file.raw)
  showResolutionError.value = false
}

// 清除文件
const clearFile = () => {
  selectedFile.value = null
  previewUrl.value = ''
  uploadResult.value = null
}

// 格式化文件大小
const formatFileSize = (size) => {
  if (!size) return ''
  if (size < 1024) return size + ' B'
  if (size < 1024 * 1024) return (size / 1024).toFixed(2) + ' KB'
  return (size / 1024 / 1024).toFixed(2) + ' MB'
}

// 上传图片
const uploadImage = async () => {
  if (!selectedFile.value) return

  uploading.value = true
  const formData = new FormData()
  formData.append('image', selectedFile.value)

  try {
    const response = await axios.post(`${API_BASE}/upload`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })

    uploadResult.value = response.data

    if (response.data.success) {
      // 分辨率验证通过，进入下一步
      ElMessage.success('图片上传成功，分辨率验证通过')
      currentStep.value = 1
    } else {
      // 分辨率验证失败
      showResolutionError.value = true
      ElMessage.error(response.data.message)
    }
  } catch (error) {
    ElMessage.error('上传失败: ' + (error.response?.data?.message || error.message))
  } finally {
    uploading.value = false
  }
}

// 返回上一步
const goBack = () => {
  currentStep.value = 0
}

// 重置到上传步骤
const resetToUpload = () => {
  showResolutionError.value = false
  clearFile()
  currentStep.value = 0
}

// 提交登记
const submitRegistration = async () => {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  processing.value = true
  currentStep.value = 2

  // 模拟处理进度
  processingProgress.value = 0
  processingStep.value = '正在验证图像...'
  
  const progressInterval = setInterval(() => {
    if (processingProgress.value < 30) {
      processingProgress.value += 5
      processingStep.value = '正在验证图像...'
    } else if (processingProgress.value < 60) {
      processingProgress.value += 5
      processingStep.value = '正在生成特征值（pHash）...'
    } else if (processingProgress.value < 90) {
      processingProgress.value += 5
      processingStep.value = '正在与数据库进行相似度比对...'
    }
  }, 200)

  try {
    const response = await axios.post(`${API_BASE}/register`, {
      title: form.title,
      author: form.author,
      registrationTime: form.registrationTime,
      workType: form.workType,
      tempPath: uploadResult.value.tempPath
    })

    clearInterval(progressInterval)
    processingProgress.value = 100
    processingStep.value = '处理完成'

    setTimeout(() => {
      registrationResult.value = response.data
      currentStep.value = 3
      processing.value = false

      if (response.data.success) {
        ElMessage.success('版权登记成功！')
      } else {
        ElMessage.warning('登记失败：检测到重复作品')
      }
    }, 500)
  } catch (error) {
    clearInterval(progressInterval)
    processing.value = false
    currentStep.value = 1
    ElMessage.error('登记失败: ' + (error.response?.data?.message || error.message))
  }
}

// 获取相似图片URL
const getSimilarImageUrl = (painting) => {
  if (!painting?.imagePath) return ''
  const filename = painting.imagePath.split('/').pop()
  return `${API_BASE}/image/${filename}`
}

// 重置所有状态
const resetAll = () => {
  currentStep.value = 0
  selectedFile.value = null
  previewUrl.value = ''
  uploading.value = false
  uploadResult.value = null
  showResolutionError.value = false
  form.title = ''
  form.author = ''
  form.registrationTime = ''
  form.workType = ''
  processing.value = false
  processingProgress.value = 0
  processingStep.value = ''
  registrationResult.value = null
}
</script>

<style scoped>
.registration-container {
  max-width: 1200px;
  margin: 0 auto;
}

.steps-bar {
  margin-bottom: 30px;
  padding: 20px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.step-content {
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.upload-card, .info-card, .preview-card, .processing-card, .result-card {
  margin-bottom: 20px;
}

.card-header {
  font-size: 18px;
  font-weight: 600;
}

.success-header {
  color: #67c23a;
}

.error-header {
  color: #f56c6c;
}

.upload-area {
  width: 100%;
}

.upload-area :deep(.el-upload-dragger) {
  width: 100%;
  height: 300px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
}

.upload-placeholder {
  text-align: center;
}

.upload-icon {
  font-size: 67px;
  color: #c0c4cc;
  margin-bottom: 16px;
}

.preview-container {
  text-align: center;
}

.preview-image {
  max-width: 100%;
  max-height: 250px;
  object-fit: contain;
  border-radius: 8px;
}

.preview-info {
  margin-top: 10px;
  color: #909399;
  font-size: 14px;
}

.action-buttons {
  margin-top: 20px;
  text-align: center;
}

.image-preview {
  text-align: center;
}

.image-preview img {
  max-width: 100%;
  max-height: 300px;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.image-info {
  margin-top: 15px;
  padding: 10px;
  background: #f5f7fa;
  border-radius: 4px;
}

.processing-card {
  text-align: center;
  padding: 60px 20px;
}

.processing-content {
  max-width: 400px;
  margin: 0 auto;
}

.processing-icon {
  font-size: 60px;
  color: #409eff;
  margin-bottom: 20px;
}

.processing-content h2 {
  margin-bottom: 10px;
  color: #303133;
}

.processing-content p {
  color: #909399;
  margin-bottom: 20px;
}

.processing-step {
  margin-top: 15px;
  font-size: 14px;
}

.registration-details {
  margin: 20px 0;
  text-align: left;
}

.new-registration-btn {
  margin-top: 20px;
}

.resolution-info {
  font-size: 16px;
  margin: 10px 0;
}

.comparison-container {
  margin: 20px 0;
  padding: 20px;
  background: #f5f7fa;
  border-radius: 8px;
}

.comparison-item {
  text-align: center;
  padding: 15px;
  background: white;
  border-radius: 8px;
}

.comparison-item h3 {
  margin-bottom: 15px;
  color: #303133;
}

.comparison-image {
  max-width: 100%;
  max-height: 200px;
  object-fit: contain;
  border-radius: 4px;
  margin-bottom: 10px;
}

.comparison-item p {
  margin: 5px 0;
  color: #606266;
  font-size: 14px;
}

.similarity-info {
  margin-top: 20px;
  text-align: center;
}

.error-card :deep(.el-result__title) {
  color: #f56c6c;
}

.success-card :deep(.el-result__title) {
  color: #67c23a;
}
</style>
