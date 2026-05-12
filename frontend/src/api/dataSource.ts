import axios from 'axios'
import type { ApiResponse, DataSource, FieldInfo, TableInfo } from '../types'
import { API_BASE_URL } from './config'

// 创建axios实例
const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 数据源API
export const dataSourceApi = {
  // 获取数据源列表
  getList: async (): Promise<ApiResponse<DataSource[]>> => {
    const response = await api.get<ApiResponse<{ list: DataSource[]; total: number; page: number; pageSize: number }>>('/data-sources')
    return {
      code: response.data.code,
      message: response.data.message,
      data: response.data.data.list,
    }
  },

  // 获取数据源详情
  getById: async (id: number): Promise<ApiResponse<DataSource>> => {
    const response = await api.get<ApiResponse<DataSource>>(`/data-sources/${id}`)
    return response.data
  },

  // 创建数据源
  create: async (dataSource: Omit<DataSource, 'id' | 'created_at' | 'updated_at'>): Promise<ApiResponse<DataSource>> => {
    const response = await api.post<ApiResponse<DataSource>>('/data-sources', dataSource)
    return response.data
  },

  // 更新数据源
  update: async (id: number, dataSource: Partial<DataSource>): Promise<ApiResponse<DataSource>> => {
    const response = await api.put<ApiResponse<DataSource>>(`/data-sources/${id}`, dataSource)
    return response.data
  },

  // 删除数据源
  delete: async (id: number): Promise<ApiResponse<void>> => {
    const response = await api.delete<ApiResponse<void>>(`/data-sources/${id}`)
    return response.data
  },

  // 测试连接
  testConnection: async (id: number): Promise<ApiResponse<{ success: boolean; message: string }>> => {
    const response = await api.post<ApiResponse<{ success: boolean; message: string }>>(`/data-sources/${id}/test`)
    return response.data
  },

  // 获取数据库表列表
  getTables: async (id: number): Promise<ApiResponse<TableInfo[]>> => {
    const response = await api.get<ApiResponse<TableInfo[]>>(`/data-sources/${id}/tables`)
    return response.data
  },

  // 获取表字段信息
  getFields: async (id: number, tableName: string): Promise<ApiResponse<FieldInfo[]>> => {
    const response = await api.get<ApiResponse<FieldInfo[]>>(`/data-sources/${id}/fields`, {
      params: { tableName },
    })
    return response.data
  },
}

export default api