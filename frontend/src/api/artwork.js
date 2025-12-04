import axios from 'axios'

// 创建axios实例
const request = axios.create({
  baseURL: '/api',
  timeout: 30000
})

// 上传图片
export function uploadImage(imageData) {
  return request({
    url: '/upload',
    method: 'post',
    data: { imageData }
  })
}

// 登记版权
export function registerArtwork(data) {
  return request({
    url: '/register',
    method: 'post',
    data
  })
}

// 获取所有作品
export function getAllArtworks() {
  return request({
    url: '/artworks',
    method: 'get'
  })
}

// 获取单个作品
export function getArtwork(id) {
  return request({
    url: '/artwork',
    method: 'get',
    params: { id }
  })
}
