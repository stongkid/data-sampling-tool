import api from './dataSource'
import type { ApiResponse, TableMapping, FieldMapping } from '../types'

export const tableMappingApi = {
  // 获取表映射列表
  getList: async (params?: { page?: number; pageSize?: number }): Promise<ApiResponse<TableMapping[]>> => {
    const response = await api.get<ApiResponse<TableMapping[]>>('/table-mappings', { params })
    return response.data
  },

  // 根据ID获取表映射
  getById: async (id: number): Promise<ApiResponse<TableMapping>> => {
    const response = await api.get<ApiResponse<TableMapping>>(`/table-mappings/${id}`)
    return response.data
  },

  // 根据数据源ID获取表映射
  getByDataSourceId: async (dataSourceId: number): Promise<ApiResponse<TableMapping[]>> => {
    const response = await api.get<ApiResponse<TableMapping[]>>(`/table-mappings/data-source/${dataSourceId}`)
    return response.data
  },

  // 批量删除数据源的所有表映射
  deleteByDataSourceId: async (dataSourceId: number): Promise<ApiResponse<void>> => {
    const response = await api.delete<ApiResponse<void>>(`/table-mappings/data-source/${dataSourceId}`)
    return response.data
  },

  // 创建表映射
  create: async (data: TableMapping): Promise<ApiResponse<TableMapping>> => {
    const response = await api.post<ApiResponse<TableMapping>>('/table-mappings', data)
    return response.data
  },

  // 更新表映射
  update: async (id: number, data: TableMapping): Promise<ApiResponse<TableMapping>> => {
    const response = await api.put<ApiResponse<TableMapping>>(`/table-mappings/${id}`, data)
    return response.data
  },

  // 删除表映射
  delete: async (id: number): Promise<ApiResponse<void>> => {
    const response = await api.delete<ApiResponse<void>>(`/table-mappings/${id}`)
    return response.data
  }
}

export const fieldMappingApi = {
  // 获取字段映射列表
  getList: async (params?: { page?: number; pageSize?: number }): Promise<ApiResponse<FieldMapping[]>> => {
    const response = await api.get<ApiResponse<FieldMapping[]>>('/field-mappings', { params })
    return response.data
  },

  // 根据ID获取字段映射
  getById: async (id: number): Promise<ApiResponse<FieldMapping>> => {
    const response = await api.get<ApiResponse<FieldMapping>>(`/field-mappings/${id}`)
    return response.data
  },

  // 根据表映射ID获取字段映射
  getByTableMappingId: async (tableMappingId: number): Promise<ApiResponse<FieldMapping[]>> => {
    const response = await api.get<ApiResponse<FieldMapping[]>>(`/field-mappings/table-mapping/${tableMappingId}`)
    return response.data
  },

  // 创建字段映射
  create: async (data: FieldMapping): Promise<ApiResponse<FieldMapping>> => {
    const response = await api.post<ApiResponse<FieldMapping>>('/field-mappings', data)
    return response.data
  },

  // 更新字段映射
  update: async (id: number, data: FieldMapping): Promise<ApiResponse<FieldMapping>> => {
    const response = await api.put<ApiResponse<FieldMapping>>(`/field-mappings/${id}`, data)
    return response.data
  },

  // 删除字段映射
  delete: async (id: number): Promise<ApiResponse<void>> => {
    const response = await api.delete<ApiResponse<void>>(`/field-mappings/${id}`)
    return response.data
  }
}
