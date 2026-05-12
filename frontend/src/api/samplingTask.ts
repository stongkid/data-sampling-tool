import axios from 'axios'
import type { ApiResponse, SamplingTask, SamplingRequest } from '../types'
import { API_BASE_URL } from './config'

// 创建axios实例
const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 抽样任务API
export const samplingTaskApi = {
  // 获取所有抽样任务
  getAllTasks: async (): Promise<ApiResponse<SamplingTask[]>> => {
    const response = await api.get<ApiResponse<SamplingTask[]>>('/sampling-tasks')
    return response.data
  },

  // 获取抽样任务详情
  getTaskById: async (id: number): Promise<ApiResponse<SamplingTask>> => {
    const response = await api.get<ApiResponse<SamplingTask>>(`/sampling-tasks/${id}`)
    return response.data
  },

  // 创建抽样任务
  createTask: async (task: SamplingRequest): Promise<ApiResponse<SamplingTask>> => {
    const response = await api.post<ApiResponse<SamplingTask>>('/sampling-tasks', task)
    return response.data
  },

  // 删除抽样任务
  deleteTask: async (id: number): Promise<ApiResponse<void>> => {
    const response = await api.delete<ApiResponse<void>>(`/sampling-tasks/${id}`)
    return response.data
  },

  // 执行抽样任务
  executeTask: async (id: number): Promise<ApiResponse<SamplingTask>> => {
    const response = await api.post<ApiResponse<SamplingTask>>(`/sampling-tasks/${id}/execute`)
    return response.data
  },

  // 导出Excel
  exportExcel: async (id: number): Promise<Blob> => {
    const response = await api.get(`/sampling-tasks/${id}/export`, {
      responseType: 'blob',
    })
    return response.data
  },

  // 重新执行抽样任务
  reExecuteTask: async (id: number, customSQL: string): Promise<ApiResponse<SamplingTask>> => {
    const response = await api.put<ApiResponse<SamplingTask>>(`/sampling-tasks/${id}/reexecute`, { custom_sql: customSQL })
    return response.data
  },
}

export default api