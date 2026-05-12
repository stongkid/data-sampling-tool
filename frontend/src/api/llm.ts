import axios from 'axios'
import type { ApiResponse, LLMConfig, LLMConfigRequest, LLMProviderInfo, SmartParseRequest, SmartParseResult } from '../types'
import { API_BASE_URL } from './config'

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 150000, // 增加到150秒
  headers: {
    'Content-Type': 'application/json',
  },
})

export const llmApi = {
  // 获取所有LLM配置
  getConfigs: async (): Promise<ApiResponse<LLMConfig[]>> => {
    const response = await api.get<ApiResponse<LLMConfig[]>>('/llm-configs')
    return response.data
  },

  // 获取单个LLM配置
  getConfig: async (id: number): Promise<ApiResponse<LLMConfig>> => {
    const response = await api.get<ApiResponse<LLMConfig>>(`/llm-configs/${id}`)
    return response.data
  },

  // 创建LLM配置
  createConfig: async (data: LLMConfigRequest): Promise<ApiResponse<LLMConfig>> => {
    const response = await api.post<ApiResponse<LLMConfig>>('/llm-configs', data)
    return response.data
  },

  // 更新LLM配置
  updateConfig: async (id: number, data: LLMConfigRequest): Promise<ApiResponse<LLMConfig>> => {
    const response = await api.put<ApiResponse<LLMConfig>>(`/llm-configs/${id}`, data)
    return response.data
  },

  // 删除LLM配置
  deleteConfig: async (id: number): Promise<ApiResponse<void>> => {
    const response = await api.delete<ApiResponse<void>>(`/llm-configs/${id}`)
    return response.data
  },

  // 测试LLM配置
  testConfig: async (id: number): Promise<ApiResponse<void>> => {
    const response = await api.post<ApiResponse<void>>(`/llm-configs/${id}/test`)
    return response.data
  },

  // 获取提供商信息
  getProviders: async (): Promise<ApiResponse<LLMProviderInfo[]>> => {
    const response = await api.get<ApiResponse<LLMProviderInfo[]>>('/llm-configs/providers')
    return response.data
  },

  // 智能解析
  smartParse: async (data: SmartParseRequest): Promise<ApiResponse<SmartParseResult>> => {
    const response = await api.post<ApiResponse<SmartParseResult>>('/sampling-tasks/smart-parse', data)
    return response.data
  },
}

export default api
