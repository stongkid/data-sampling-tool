import { useState, useEffect } from 'react'
import { Table, Button, message, Space, Card, Descriptions, Tag, Modal, Form, Input, Switch, Popconfirm, Tooltip } from 'antd'
import { EyeOutlined, EditOutlined, ExportOutlined, DeleteOutlined, SaveOutlined, DatabaseOutlined, TableOutlined, KeyOutlined, TagOutlined, ReloadOutlined } from '@ant-design/icons'
import { dataSourceApi } from '../api/dataSource'
import { tableMappingApi, fieldMappingApi } from '../api/tableMapping'
import type { DataSource, FieldInfo, TableMapping, FieldMapping, TableInfo } from '../types'

export default function TableStructureManagement() {
  const [dataSources, setDataSources] = useState<DataSource[]>([])
  const [selectedDataSource, setSelectedDataSource] = useState<DataSource | null>(null)
  const [tables, setTables] = useState<TableInfo[]>([])
  const [tableMappings, setTableMappings] = useState<TableMapping[]>([])
  const [fields, setFields] = useState<FieldInfo[]>([])
  const [fieldMappings, setFieldMappings] = useState<FieldMapping[]>([])
  const [loading, setLoading] = useState(false)
  const [selectedTable, setSelectedTable] = useState<string>('')
  const [selectedTableMapping, setSelectedTableMapping] = useState<TableMapping | null>(null)

  // 批量删除选中的表/字段
  const [selectedTableKeys, setSelectedTableKeys] = useState<React.Key[]>([])
  const [selectedFieldKeys, setSelectedFieldKeys] = useState<React.Key[]>([])

  // 表映射编辑模态框
  const [tableMappingModalVisible, setTableMappingModalVisible] = useState(false)
  const [tableMappingForm] = Form.useForm()

  // 字段映射编辑模态框
  const [fieldMappingModalVisible, setFieldMappingModalVisible] = useState(false)
  const [fieldMappingForm] = Form.useForm()

  // 字段列表模态框
  const [fieldListModalVisible, setFieldListModalVisible] = useState(false)

  // 加载数据源列表
  const loadDataSources = async () => {
    try {
      const response = await dataSourceApi.getList()
      if (response.code === 200) {
        setDataSources(response.data)
      } else {
        message.error(response.message || '加载数据源失败')
      }
    } catch (error) {
      console.error('加载数据源失败:', error)
      message.error('加载数据源失败')
    }
  }

  useEffect(() => {
    loadDataSources()
  }, [])

  // 刷新表列表（从映射关系获取最新数据）
  const refreshTableList = async (dataSourceId?: number) => {
    if (!selectedDataSource) return

    const id = dataSourceId || selectedDataSource.id

    const mappingsResponse = await tableMappingApi.getByDataSourceId(id)
    const existingMappings = mappingsResponse.code === 200 ? (mappingsResponse.data || []) : []
    setTableMappings(existingMappings)

    // 将映射关系转换为表列表格式
    const tableListFromMappings: TableInfo[] = existingMappings
      .filter((mapping: TableMapping) => mapping.table_name)
      .map((mapping: TableMapping) => ({
        table_name: mapping.table_name!,
        comment: mapping.description || '',
      }))
    setTables(tableListFromMappings)
  }

  // 选择数据源
  const handleSelectDataSource = async (dataSource: DataSource) => {
    setSelectedDataSource(dataSource)
    setTables([])
    setTableMappings([])
    setFields([])
    setFieldMappings([])
    setSelectedTable('')
    setSelectedTableMapping(null)
    setSelectedTableKeys([])
    setSelectedFieldKeys([])
    setLoading(true)
    try {
      // 先获取表映射关系
      const mappingsResponse = await tableMappingApi.getByDataSourceId(dataSource.id)
      const existingMappings = mappingsResponse.code === 200 ? (mappingsResponse.data || []) : []
      
      // 如果存在映射关系，直接使用映射数据
      if (existingMappings.length > 0) {
        setTableMappings(existingMappings)
        const tableListFromMappings: TableInfo[] = existingMappings
          .filter((mapping: TableMapping) => mapping.table_name)
          .map((mapping: TableMapping) => ({
            table_name: mapping.table_name!,
            comment: mapping.description || '',
          }))
        setTables(tableListFromMappings)
        message.info(`已加载 ${existingMappings.length} 个已保存的表映射`)
      } else {
        // 没有映射关系，连接数据源查询表列表
        const tablesResponse = await dataSourceApi.getTables(dataSource.id)
        if (tablesResponse.code === 200) {
          const tableList = tablesResponse.data || []
          if (tableList.length === 0) {
            message.info('该数据源中没有表')
          }
          setTables(tableList)
        } else {
          message.error(tablesResponse.message || '获取表列表失败')
        }
      }
    } catch (error) {
      console.error('获取表列表失败:', error)
      message.error('获取表列表失败')
    } finally {
      setLoading(false)
    }
  }

  // 从数据源重新加载表列表
  const reloadFromDataSource = async () => {
    if (!selectedDataSource) {
      message.error('请先选择数据源')
      return
    }
    
    setLoading(true)
    try {
      const tablesResponse = await dataSourceApi.getTables(selectedDataSource.id)
      if (tablesResponse.code === 200) {
        const tableList = tablesResponse.data || []
        if (tableList.length === 0) {
          message.info('该数据源中没有表')
        }
        setTables(tableList)
        message.success(`已从数据源重新加载 ${tableList.length} 个表`)
      } else {
        message.error(tablesResponse.message || '获取表列表失败')
      }
    } catch (error) {
      console.error('获取表列表失败:', error)
      message.error('获取表列表失败')
    } finally {
      setLoading(false)
    }
  }

  // 刷新字段列表（从映射关系获取最新数据）
  const refreshFieldList = async (tableMappingId: number, tableName: string, dataSourceId: number) => {
    // 先获取字段映射
    const fieldMappingsResponse = await fieldMappingApi.getByTableMappingId(tableMappingId)
    const existingFieldMappings = fieldMappingsResponse.code === 200 ? (fieldMappingsResponse.data || []) : []
    setFieldMappings(existingFieldMappings)

    // 如果存在字段映射，使用映射数据
    if (existingFieldMappings.length > 0) {
      const fieldListFromMappings: FieldInfo[] = existingFieldMappings.map((mapping: FieldMapping) => ({
        field_name: mapping.field_name || '',
        field_type: mapping.field_type || '',
        nullable: false,
        comment: mapping.description || '',
      }))
      setFields(fieldListFromMappings)
    } else {
      // 没有字段映射，从数据库获取
      const response = await dataSourceApi.getFields(dataSourceId, tableName)
      if (response.code === 200) {
        setFields(response.data || [])
      }
    }
  }

  // 查看表字段
  const handleViewFields = async (tableName: string, tableMapping: TableMapping | null) => {
    setSelectedTable(tableName)
    setSelectedTableMapping(tableMapping)
    setFields([])
    setFieldMappings([])
    setSelectedFieldKeys([])
    
    // 先打开模态框，提升用户体验
    setFieldListModalVisible(true)
    setLoading(true)
    
    try {
      if (!selectedDataSource) {
        message.error('请先选择数据源')
        setLoading(false)
        return
      }

      // 如果有表映射，先查询字段映射
      if (tableMapping && tableMapping.id) {
        await refreshFieldList(tableMapping.id, tableName, selectedDataSource.id)
      } else {
        // 没有表映射，直接从数据库获取字段
        const response = await dataSourceApi.getFields(selectedDataSource.id, tableName)
        if (response.code === 200) {
          setFields(response.data || [])
        } else {
          message.error(response.message || '获取字段信息失败')
        }
      }
    } catch (error) {
      console.error('获取字段信息失败:', error)
      message.error('获取字段信息失败')
    } finally {
      setLoading(false)
    }
  }

  // 打开表映射编辑模态框
  const openTableMappingModal = (tableName: string, existingMapping?: TableMapping) => {
    setTableMappingModalVisible(true)
    // 从表列表中获取注释作为默认描述
    const tableInfo = tables.find(t => t.table_name === tableName)
    if (existingMapping) {
      tableMappingForm.setFieldsValue({
        table_name: tableName,
        description: existingMapping.description || tableInfo?.comment || '',
      })
    } else {
      tableMappingForm.setFieldsValue({
        table_name: tableName,
        description: tableInfo?.comment || '',
      })
    }
  }

  // 保存表映射
  const saveTableMapping = async () => {
    try {
      const values = await tableMappingForm.validateFields()
      
      if (!selectedDataSource) {
        message.error('请先选择数据源')
        return
      }

      // 查找现有映射
      const existingMapping = tableMappings.find(m => m.table_name === values.table_name)
      
      if (existingMapping && existingMapping.id) {
        // 更新现有映射
        const response = await tableMappingApi.update(existingMapping.id, {
          ...existingMapping,
          table_name: values.table_name,
          description: values.description,
        })
        if (response.code === 200) {
          message.success('更新成功')
          if (selectedDataSource) {
            await refreshTableList(selectedDataSource.id)
          }
        } else {
          message.error(response.message || '更新失败')
        }
      } else {
        // 创建新映射
        const response = await tableMappingApi.create({
          data_source_id: selectedDataSource.id,
          table_name: values.table_name,
          description: values.description,
        })
        if (response.code === 200) {
          message.success('创建成功')
          await refreshTableList()
        } else {
          message.error(response.message || '创建失败')
        }
      }
      
      closeTableMappingModal()
    } catch (error) {
      console.error('保存失败:', error)
      message.error('保存失败')
    }
  }

  // 关闭表映射编辑模态框
  const closeTableMappingModal = () => {
    setTableMappingModalVisible(false)
    tableMappingForm.resetFields()
  }

  // 打开字段映射编辑模态框
  const openFieldMappingModal = (fieldInfo: FieldInfo, existingMapping?: FieldMapping) => {
    setFieldMappingModalVisible(true)
    if (existingMapping) {
      fieldMappingForm.setFieldsValue({
        field_name: fieldInfo.field_name,
        field_type: fieldInfo.field_type,
        description: existingMapping.description || fieldInfo.comment || '',
        is_key_field: existingMapping.is_key_field
      })
    } else {
      fieldMappingForm.setFieldsValue({
        field_name: fieldInfo.field_name,
        field_type: fieldInfo.field_type,
        description: fieldInfo.comment || '',
        is_key_field: false
      })
    }
  }

  // 关闭字段映射编辑模态框
  const closeFieldMappingModal = () => {
    setFieldMappingModalVisible(false)
    fieldMappingForm.resetFields()
  }

  // 保存字段映射
  const saveFieldMapping = async () => {
    try {
      const values = await fieldMappingForm.validateFields()
      
      if (!selectedTableMapping || !selectedTableMapping.id) {
        message.error('请先为此表创建表映射')
        return
      }

      const existingMapping = fieldMappings.find(m => m.field_name === values.field_name)

      if (existingMapping && existingMapping.id) {
        // 更新现有映射
        const response = await fieldMappingApi.update(existingMapping.id, {
          ...existingMapping,
          field_type: values.field_type,
          description: values.description,
          is_key_field: values.is_key_field
        })
        if (response.code === 200) {
          message.success('更新成功')
          if (selectedTableMapping && selectedTableMapping.id && selectedDataSource) {
            await refreshFieldList(selectedTableMapping.id, selectedTable, selectedDataSource.id)
          }
        } else {
          message.error(response.message || '更新失败')
        }
      } else {
        // 创建新映射
        const response = await fieldMappingApi.create({
          table_mapping_id: selectedTableMapping.id,
          field_name: values.field_name,
          field_type: values.field_type,
          description: values.description,
          is_key_field: values.is_key_field || false
        })
        if (response.code === 200) {
          message.success('创建成功')
          if (selectedTableMapping && selectedTableMapping.id && selectedDataSource) {
            await refreshFieldList(selectedTableMapping.id, selectedTable, selectedDataSource.id)
          }
        } else {
          message.error(response.message || '创建失败')
        }
      }
      
      closeFieldMappingModal()
    } catch (error) {
      console.error('保存失败:', error)
      message.error('保存失败')
    }
  }

  // 导出表信息
  const exportTableInfo = () => {
    if (!selectedDataSource) return

    const exportData = tables.map(tableInfo => {
      const mapping = tableMappings.find(m => m.table_name === tableInfo.table_name)
      return {
        '表名': tableInfo.table_name,
        '表注释': tableInfo.comment || '',
        '描述': mapping?.description || '',
      }
    })

    const headers = Object.keys(exportData[0] || {})
    const csvContent = [
      headers.join(','),
      ...exportData.map(row => headers.map(header => `"${row[header as keyof typeof row]}"`).join(','))
    ].join('\n')

    const blob = new Blob(['\ufeff' + csvContent], { type: 'text/csv;charset=utf-8;' })
    const link = document.createElement('a')
    link.href = URL.createObjectURL(blob)
    link.download = `${selectedDataSource.name}_表信息_${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    message.success('导出成功')
  }

  // 删除表映射
  const deleteTableMapping = async (tableName: string) => {
    const mapping = tableMappings.find(m => m.table_name === tableName)
    if (!mapping) {
      message.info('该表没有映射关系，无需删除')
      return
    }

    try {
      const response = await tableMappingApi.delete(mapping.id!)
      if (response.code === 200) {
        message.success('删除成功')
        if (selectedDataSource) {
          await refreshTableList(selectedDataSource.id)
        }
      } else {
        message.error(response.message || '删除失败')
      }
    } catch (error) {
      console.error('删除失败:', error)
      message.error('删除失败')
    }
  }

  // 删除字段映射
  const deleteFieldMapping = async (fieldName: string) => {
    const mapping = fieldMappings.find(m => m.field_name === fieldName)
    if (!mapping) {
      message.info('该字段没有映射关系，无需删除')
      return
    }

    try {
      const response = await fieldMappingApi.delete(mapping.id!)
      if (response.code === 200) {
        message.success('删除成功')
        if (selectedTableMapping && selectedTableMapping.id && selectedDataSource) {
          await refreshFieldList(selectedTableMapping.id, selectedTable, selectedDataSource.id)
        }
      } else {
        message.error(response.message || '删除失败')
      }
    } catch (error) {
      console.error('删除失败:', error)
      message.error('删除失败')
    }
  }

  // 批量保存表映射
  const saveAllTableMappings = async () => {
    if (!selectedDataSource) {
      message.error('请先选择数据源')
      return
    }

    if (tables.length === 0) {
      message.info('没有可保存的表')
      return
    }

    setLoading(true)
    try {
      let successCount = 0
      let failCount = 0

      for (const tableInfo of tables) {
        const existingMapping = tableMappings.find(m => m.table_name === tableInfo.table_name)
        if (existingMapping) {
          successCount++
          continue
        }

        const response = await tableMappingApi.create({
          data_source_id: selectedDataSource.id,
          table_name: tableInfo.table_name,
          description: tableInfo.comment || '',
        })

        if (response.code === 200) {
          successCount++
        } else {
          failCount++
        }
      }

      if (selectedDataSource) {
        await refreshTableList(selectedDataSource.id)
      }

      if (failCount === 0) {
        message.success(`成功保存 ${successCount} 个表映射`)
      } else {
        message.warning(`保存完成：成功 ${successCount} 个，失败 ${failCount} 个`)
      }
    } catch (error) {
      console.error('批量保存失败:', error)
      message.error('批量保存失败')
    } finally {
      setLoading(false)
    }
  }

  // 批量保存所有表的字段映射
  const saveAllFieldMappingsForDataSource = async () => {
    if (!selectedDataSource) {
      message.error('请先选择数据源')
      return
    }

    if (tableMappings.length === 0) {
      message.info('没有已保存的表映射，请先保存表映射')
      return
    }

    setLoading(true)
    try {
      let successCount = 0
      let failCount = 0

      // 遍历所有表映射
      for (const mapping of tableMappings) {
        if (!mapping.id || !mapping.table_name) continue

        // 获取表的字段信息
        const fieldsResponse = await dataSourceApi.getFields(selectedDataSource.id, mapping.table_name)
        if (fieldsResponse.code !== 200) {
          console.warn(`获取表 ${mapping.table_name} 的字段信息失败`)
          continue
        }

        const fields = fieldsResponse.data || []
        
        // 获取已有的字段映射
        const existingFieldMappingsResponse = await fieldMappingApi.getByTableMappingId(mapping.id)
        const existingFieldMappings = existingFieldMappingsResponse.code === 200 
          ? (existingFieldMappingsResponse.data || []) 
          : []

        // 保存字段映射
        for (const field of fields) {
          const existingFieldMapping = existingFieldMappings.find((m: FieldMapping) => m.field_name === field.field_name)
          if (existingFieldMapping) {
            // 已存在，跳过
            continue
          }

          const response = await fieldMappingApi.create({
            table_mapping_id: mapping.id,
            field_name: field.field_name,
            field_type: field.field_type,
            description: field.comment || '',
            is_key_field: false
          })

          if (response.code === 200) {
            successCount++
          } else {
            failCount++
          }
        }
      }

      // 显示结果
      if (successCount === 0 && failCount === 0) {
        message.info('所有字段映射已存在，无需保存')
      } else if (failCount === 0) {
        message.success(`成功保存 ${successCount} 个字段映射`)
      } else {
        message.warning(`保存完成：成功 ${successCount} 个，失败 ${failCount} 个`)
      }
    } catch (error) {
      console.error('批量保存字段映射失败:', error)
      message.error('批量保存字段映射失败')
    } finally {
      setLoading(false)
    }
  }

  // 批量删除选中的表映射
  const deleteSelectedTableMappings = async () => {
    if (selectedTableKeys.length === 0) {
      message.info('请先选择要删除的表')
      return
    }

    setLoading(true)
    try {
      let successCount = 0
      let failCount = 0

      for (const key of selectedTableKeys) {
        const mapping = tableMappings.find(m => m.table_name === key)
        if (mapping && mapping.id) {
          const response = await tableMappingApi.delete(mapping.id)
          if (response.code === 200) {
            successCount++
          } else {
            failCount++
          }
        }
      }

      await refreshTableList()
      setSelectedTableKeys([])
      
      if (failCount === 0) {
        message.success(`成功删除 ${successCount} 个表映射`)
      } else {
        message.warning(`删除完成：成功 ${successCount} 个，失败 ${failCount} 个`)
      }
    } catch (error) {
      console.error('批量删除失败:', error)
      message.error('批量删除失败')
    } finally {
      setLoading(false)
    }
  }

  // 批量保存字段映射
  const saveAllFieldMappings = async () => {
    if (!selectedTableMapping || !selectedTableMapping.id) {
      message.error('请先为此表创建表映射')
      return
    }

    if (fields.length === 0) {
      message.info('没有可保存的字段')
      return
    }

    setLoading(true)
    try {
      let successCount = 0
      let failCount = 0

      for (const fieldInfo of fields) {
        const existingMapping = fieldMappings.find(m => m.field_name === fieldInfo.field_name)
        if (existingMapping) {
          successCount++
          continue
        }

        const response = await fieldMappingApi.create({
          table_mapping_id: selectedTableMapping.id,
          field_name: fieldInfo.field_name,
          field_type: fieldInfo.field_type,
          description: fieldInfo.comment || '',
          is_key_field: false
        })

        if (response.code === 200) {
          successCount++
        } else {
          failCount++
        }
      }

      if (selectedTableMapping && selectedTableMapping.id && selectedDataSource) {
        await refreshFieldList(selectedTableMapping.id, selectedTable, selectedDataSource.id)
      }

      if (failCount === 0) {
        message.success(`成功保存 ${successCount} 个字段映射`)
      } else {
        message.warning(`保存完成：成功 ${successCount} 个，失败 ${failCount} 个`)
      }
    } catch (error) {
      console.error('批量保存失败:', error)
      message.error('批量保存失败')
    } finally {
      setLoading(false)
    }
  }

  // 批量删除选中的字段映射
  const deleteSelectedFieldMappings = async () => {
    if (selectedFieldKeys.length === 0) {
      message.info('请先选择要删除的字段')
      return
    }

    if (!selectedTableMapping || !selectedTableMapping.id) {
      message.error('请先选择表映射')
      return
    }

    setLoading(true)
    try {
      let successCount = 0
      let failCount = 0

      for (const key of selectedFieldKeys) {
        const mapping = fieldMappings.find(m => m.field_name === key)
        if (mapping && mapping.id) {
          const response = await fieldMappingApi.delete(mapping.id)
          if (response.code === 200) {
            successCount++
          } else {
            failCount++
          }
        }
      }

      await refreshFieldList(selectedTableMapping.id, selectedTable, selectedDataSource!.id)
      setSelectedFieldKeys([])
      
      if (failCount === 0) {
        message.success(`成功删除 ${successCount} 个字段映射`)
      } else {
        message.warning(`删除完成：成功 ${successCount} 个，失败 ${failCount} 个`)
      }
    } catch (error) {
      console.error('批量删除失败:', error)
      message.error('批量删除失败')
    } finally {
      setLoading(false)
    }
  }

  // 表格行选择配置
  const tableRowSelection = {
    selectedTableKeys,
    onChange: (newSelectedRowKeys: React.Key[]) => {
      setSelectedTableKeys(newSelectedRowKeys)
    },
  }

  // 字段行选择配置
  const fieldRowSelection = {
    selectedFieldKeys,
    onChange: (newSelectedRowKeys: React.Key[]) => {
      setSelectedFieldKeys(newSelectedRowKeys)
    },
  }

  const tableColumns = [
    {
      title: '序号',
      key: 'index',
      width: 60,
      render: (_: any, __: any, index: number) => index + 1,
    },
    {
      title: '表名',
      dataIndex: 'table_name',
      key: 'table_name',
      width: 200,
      render: (_: any, record: TableInfo) => (
        <div>
          <div style={{ fontWeight: 500 }}>{record.table_name}</div>
          <div style={{ fontSize: '12px', color: '#999' }}>
            {record.comment || '无注释'}
          </div>
        </div>
      ),
    },
    {
      title: '表注释',
      dataIndex: 'comment',
      key: 'comment',
      width: 200,
      render: (comment: string) => comment || '-',
    },
    {
      title: '操作',
      key: 'action',
      width: 280,
      render: (_: any, record: TableInfo) => {
        const mapping = tableMappings.find(m => m.table_name === record.table_name)
        return (
          <Space size="small">
            <Button
              type="primary"
              size="small"
              icon={<EyeOutlined />}
              onClick={() => handleViewFields(record.table_name, mapping || null)}
            >
              查看字段
            </Button>
            <Button
              size="small"
              icon={<EditOutlined />}
              onClick={() => openTableMappingModal(record.table_name, mapping || undefined)}
            >
              编辑映射
            </Button>
            <Popconfirm
              title="确认删除"
              description={mapping ? "确定要删除此表的映射关系吗？" : "确定要删除此表吗？（未保存映射)"}
              onConfirm={() => deleteTableMapping(record.table_name)}
              okText="确定"
              cancelText="取消"
            >
              <Button
                size="small"
                danger
                icon={<DeleteOutlined />}
              >
                删除映射
              </Button>
            </Popconfirm>
          </Space>
        )
      },
    },
  ]

  const fieldColumns = [
    {
      title: '序号',
      key: 'index',
      width: 60,
      render: (_: any, __: any, index: number) => index + 1,
    },
    {
      title: '字段名',
      dataIndex: 'field_name',
      key: 'field_name',
      width: 150,
    },
    {
      title: '类型',
      dataIndex: 'field_type',
      key: 'field_type',
      width: 100,
      render: (type: string) => <Tag color="blue">{type}</Tag>,
    },
    {
      title: '字段注释',
      dataIndex: 'comment',
      key: 'comment',
      width: 200,
      render: (comment: string) => comment || '-',
    },
    {
      title: '操作',
      key: 'action',
      width: 150,
      render: (_: any, record: FieldInfo) => (
        <Space size="small">
          <Button
            size="small"
            icon={<EditOutlined />}
            onClick={() => openFieldMappingModal(record, fieldMappings.find(m => m.field_name === record.field_name) || undefined)}
            disabled={!selectedTableMapping}
          >
            编辑
          </Button>
          <Popconfirm
            title="确认删除"
            description="确定要删除此字段的映射关系吗？"
            onConfirm={() => record.field_name && deleteFieldMapping(record.field_name)}
            okText="确定"
            cancelText="取消"
            disabled={!fieldMappings.find(m => m.field_name === record.field_name)}
          >
            <Button
              size="small"
              danger
              icon={<DeleteOutlined />}
              disabled={!fieldMappings.find(m => m.field_name === record.field_name)}
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div className="fade-in">
      <Card 
        title={
          <div style={{ display: 'flex', alignItems: 'center', fontSize: '16px', fontWeight: 600 }}>
            <DatabaseOutlined style={{ marginRight: 12, color: '#1890ff', fontSize: 20 }} />
            数据源选择
          </div>
        }
        style={{ marginBottom: 24 }}
      >
        <Space wrap size="middle">
          {dataSources.length === 0 ? (
            <div style={{ color: '#8c8c8c', padding: '20px 0' }}>
              暂无数据源，请先创建数据源
            </div>
          ) : (
            dataSources.map(dataSource => (
              <Button
                key={dataSource.id}
                type={selectedDataSource?.id === dataSource.id ? 'primary' : 'default'}
                size="middle"
                onClick={() => handleSelectDataSource(dataSource)}
                style={{ 
                  borderRadius: 8,
                  fontWeight: 500,
                  minWidth: 140,
                }}
              >
                <DatabaseOutlined style={{ marginRight: 8 }} />
                {dataSource.name}
              </Button>
            ))
          )}
        </Space>
      </Card>

      {selectedDataSource && (
        <>
          <Card 
            title={
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', alignItems: 'center', fontSize: '16px', fontWeight: 600 }}>
                  <TableOutlined style={{ marginRight: 12, color: '#52c41a', fontSize: 20 }} />
                  表结构 - {selectedDataSource.name}
                </div>
                <Space>
                  <Tooltip title="从数据源重新加载表列表">
                    <Button
                      type="default"
                      size="middle"
                      icon={<ReloadOutlined />}
                      onClick={reloadFromDataSource}
                      loading={loading}
                      style={{ borderRadius: 8, fontWeight: 500 }}
                    >
                      重新加载
                    </Button>
                  </Tooltip>
                  <Tooltip title="批量保存所有表的映射关系">
                    <Button
                      type="primary"
                      size="middle"
                      icon={<SaveOutlined />}
                      onClick={saveAllTableMappings}
                      disabled={tables.length === 0}
                      loading={loading}
                      style={{ borderRadius: 8, fontWeight: 500 }}
                    >
                      批量保存映射
                    </Button>
                  </Tooltip>
                  <Tooltip title="批量保存所有表的字段映射关系（需先保存表映射）">
                    <Button
                      type="default"
                      size="middle"
                      icon={<SaveOutlined />}
                      onClick={saveAllFieldMappingsForDataSource}
                      disabled={tableMappings.length === 0}
                      loading={loading}
                      style={{ borderRadius: 8, fontWeight: 500 }}
                    >
                      批量保存字段映射
                    </Button>
                  </Tooltip>
                  <Popconfirm
                    title="确认批量删除"
                    description={`确定要删除选中的 ${selectedTableKeys.length} 个表映射吗？`}
                    onConfirm={deleteSelectedTableMappings}
                    okText="确定"
                    cancelText="取消"
                    disabled={selectedTableKeys.length === 0}
                  >
                    <Button
                      type="default"
                      size="middle"
                      danger
                      icon={<DeleteOutlined />}
                      disabled={selectedTableKeys.length === 0}
                      style={{ borderRadius: 8, fontWeight: 500 }}
                    >
                      批量删除映射
                    </Button>
                  </Popconfirm>
                  <Tooltip title="导出表信息为CSV文件">
                    <Button
                      type="default"
                      size="middle"
                      icon={<ExportOutlined />}
                      onClick={exportTableInfo}
                      disabled={tables.length === 0}
                      style={{ borderRadius: 8, fontWeight: 500 }}
                    >
                      导出表信息
                    </Button>
                  </Tooltip>
                </Space>
              </div>
            }
            loading={loading}
            style={{ marginBottom: 24 }}
          >
            <div style={{ marginBottom: 16 }}>
              <h3 style={{ fontSize: 14, fontWeight: 600, color: '#262626', marginBottom: 12 }}>
                表列表
              </h3>
            </div>

            <Table
              rowKey="table_name"
              columns={tableColumns}
              dataSource={tables}
              loading={loading}
              pagination={false}
              size="middle"
              scroll={{ x: 800 }}
              rowSelection={tableRowSelection}
            />
          </Card>

          <Card 
            title={
              <div style={{ display: 'flex', alignItems: 'center', fontSize: '16px', fontWeight: 600 }}>
                <DatabaseOutlined style={{ marginRight: 12, color: '#722ed1', fontSize: 20 }} />
                数据源信息 - {selectedDataSource.name}
              </div>
            }
          >
            <Descriptions column={2} bordered size="small">
              <Descriptions.Item label="数据源名称" labelStyle={{ fontWeight: 500 }}>
                {selectedDataSource.name}
              </Descriptions.Item>
              <Descriptions.Item label="数据库类型" labelStyle={{ fontWeight: 500 }}>
                <Tag color={selectedDataSource.db_type === 'mysql' ? 'blue' : 'green'}>
                  {selectedDataSource.db_type?.toUpperCase()}
                </Tag>
              </Descriptions.Item>
              <Descriptions.Item label="主机" labelStyle={{ fontWeight: 500 }}>
                {selectedDataSource.host}
              </Descriptions.Item>
              <Descriptions.Item label="端口" labelStyle={{ fontWeight: 500 }}>
                {selectedDataSource.port}
              </Descriptions.Item>
              <Descriptions.Item label="数据库" labelStyle={{ fontWeight: 500 }}>
                {selectedDataSource.database}
              </Descriptions.Item>
              <Descriptions.Item label="用户名" labelStyle={{ fontWeight: 500 }}>
                {selectedDataSource.username}
              </Descriptions.Item>
              <Descriptions.Item label="创建时间" span={2} labelStyle={{ fontWeight: 500 }}>
                {(() => {
                  try {
                    const date = new Date(selectedDataSource.created_at)
                    return (
                      <div>
                        <div style={{ fontWeight: 500 }}>{date.toLocaleDateString('zh-CN')}</div>
                        <div style={{ fontSize: '12px', color: '#8c8c8c' }}>{date.toLocaleTimeString('zh-CN')}</div>
                      </div>
                    )
                  } catch (error) {
                    return selectedDataSource.created_at
                  }
                })()}
              </Descriptions.Item>
            </Descriptions>
          </Card>
        </>
      )}

      {/* 表映射编辑模态框 */}
      <Modal
        title={
          <div style={{ display: 'flex', alignItems: 'center', fontSize: 16, fontWeight: 600 }}>
            <TableOutlined style={{ marginRight: 8, color: '#1890ff' }} />
            编辑表映射
          </div>
        }
        open={tableMappingModalVisible}
        onOk={saveTableMapping}
        onCancel={closeTableMappingModal}
        width={600}
        okText="保存"
        cancelText="取消"
        okButtonProps={{ style: { borderRadius: 6 } }}
        cancelButtonProps={{ style: { borderRadius: 6 } }}
      >
        <Form form={tableMappingForm} layout="vertical">
          <Form.Item label="表名" name="table_name">
            <Input disabled />
          </Form.Item>
          <Form.Item label="描述" name="description">
            <Input.TextArea rows={3} placeholder="请输入表的描述信息" />
          </Form.Item>
        </Form>
      </Modal>

      {/* 字段映射编辑模态框 */}
      <Modal
        title={
          <div style={{ display: 'flex', alignItems: 'center', fontSize: 16, fontWeight: 600 }}>
            <KeyOutlined style={{ marginRight: 8, color: '#52c41a' }} />
            编辑字段映射
          </div>
        }
        open={fieldMappingModalVisible}
        onOk={saveFieldMapping}
        onCancel={closeFieldMappingModal}
        width={600}
        okText="保存"
        cancelText="取消"
        okButtonProps={{ style: { borderRadius: 6 } }}
        cancelButtonProps={{ style: { borderRadius: 6 } }}
      >
        <Form form={fieldMappingForm} layout="vertical">
          <Form.Item label="字段名" name="field_name">
            <Input disabled />
          </Form.Item>
          <Form.Item label="字段类型" name="field_type">
            <Input disabled />
          </Form.Item>
          <Form.Item label="描述" name="description">
            <Input.TextArea rows={2} placeholder="请输入字段的描述信息" />
          </Form.Item>
          <Form.Item label="是否关键字段" name="is_key_field" valuePropName="checked">
            <Switch checkedChildren="是" unCheckedChildren="否" />
          </Form.Item>
        </Form>
      </Modal>

      {/* 字段列表模态框 */}
      <Modal
        title={
          <div style={{ display: 'flex', alignItems: 'center', fontSize: 16, fontWeight: 600 }}>
            <KeyOutlined style={{ marginRight: 8, color: '#1890ff' }} />
            字段信息 - {selectedTable}
            <Tag color="blue" style={{ marginLeft: 12 }}>
              {fields.length} 个字段
            </Tag>
          </div>
        }
        open={fieldListModalVisible}
        onCancel={() => setFieldListModalVisible(false)}
        footer={null}
        width={900}
      >
        <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Space>
            <Tooltip title="批量保存所有字段的映射关系">
              <Button
                type="primary"
                size="small"
                icon={<SaveOutlined />}
                onClick={saveAllFieldMappings}
                disabled={!selectedTableMapping}
                loading={loading}
                style={{ borderRadius: 6, fontWeight: 500 }}
              >
                批量保存映射
              </Button>
            </Tooltip>
            <Popconfirm
              title="确认批量删除"
              description={`确定要删除选中的 ${selectedFieldKeys.length} 个字段映射吗？`}
              onConfirm={deleteSelectedFieldMappings}
              okText="确定"
              cancelText="取消"
              disabled={selectedFieldKeys.length === 0}
            >
              <Button
                type="default"
                size="small"
                danger
                icon={<DeleteOutlined />}
                disabled={selectedFieldKeys.length === 0 || !selectedTableMapping}
                style={{ borderRadius: 6, fontWeight: 500 }}
              >
                批量删除映射
              </Button>
            </Popconfirm>
          </Space>
        </div>
        {!selectedTableMapping && (
          <div style={{ 
            marginBottom: 16, 
            padding: '12px 16px', 
            background: '#fffbe6', 
            border: '1px solid #ffe58f', 
            borderRadius: 8,
            display: 'flex',
            alignItems: 'center',
          }}>
            <TagOutlined style={{ color: '#faad14', marginRight: 8, fontSize: 16 }} />
            <span style={{ color: '#faad14', fontSize: 13 }}>提示：请先为此表创建表映射，然后才能编辑字段映射</span>
          </div>
        )}
        <Table
          rowKey="field_name"
          columns={fieldColumns}
          dataSource={fields}
          loading={loading}
          pagination={false}
          size="middle"
          scroll={{ x: 1000, y: 400 }}
          rowSelection={fieldRowSelection}
        />
      </Modal>
    </div>
  )
}
