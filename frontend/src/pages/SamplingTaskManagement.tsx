import { useState, useEffect } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Select, message, Space, Popconfirm, Card, Descriptions, Tag, Row, Col, Divider, Alert, Tooltip, Collapse } from 'antd'
import { PlusOutlined, PlayCircleOutlined, DownloadOutlined, DeleteOutlined, EyeOutlined, MinusCircleOutlined, InfoCircleOutlined, ExperimentOutlined, RobotOutlined, ThunderboltOutlined } from '@ant-design/icons'
import { samplingTaskApi } from '../api/samplingTask'
import { dataSourceApi } from '../api/dataSource'
import { llmApi } from '../api/llm'
import type { SamplingTask, DataSource, FieldInfo, LLMConfig, SmartParseResult } from '../types'

const { Option } = Select

const OPERATORS = [
  { label: '等于 (=)', value: '=' },
  { label: '不等于 (!=)', value: '!=' },
  { label: '大于 (>)', value: '>' },
  { label: '大于等于 (>=)', value: '>=' },
  { label: '小于 (<)', value: '<' },
  { label: '小于等于 (<=)', value: '<=' },
  { label: '包含 (LIKE)', value: 'LIKE' },
  { label: '不包含 (NOT LIKE)', value: 'NOT LIKE' },
  { label: '在...之间 (BETWEEN)', value: 'BETWEEN' },
  { label: '在列表中 (IN)', value: 'IN' },
]

const JOIN_TYPES = [
  { label: '左连接 (LEFT JOIN)', value: 'left' },
  { label: '内连接 (INNER JOIN)', value: 'inner' },
  { label: '右连接 (RIGHT JOIN)', value: 'right' },
]

export default function SamplingTaskManagement() {
  const [tasks, setTasks] = useState<SamplingTask[]>([])
  const [dataSources, setDataSources] = useState<DataSource[]>([])
  const [llmConfigs, setLLMConfigs] = useState<LLMConfig[]>([])
  const [tables, setTables] = useState<string[]>([])
  const [fields, setFields] = useState<FieldInfo[]>([])
  const [loading, setLoading] = useState(false)
  const [modalVisible, setModalVisible] = useState(false)
  const [detailVisible, setDetailVisible] = useState(false)
  const [selectedTask, setSelectedTask] = useState<SamplingTask | null>(null)
  const [form] = Form.useForm()
  const [executingId, setExecutingId] = useState<number | null>(null)
  const [parsing, setParsing] = useState(false)
  const [parseResult, setParseResult] = useState<SmartParseResult | null>(null)
  const [generatedSQL, setGeneratedSQL] = useState<string>('')
  const [isEditingSQL, setIsEditingSQL] = useState<boolean>(false)
  const [editedSQL, setEditedSQL] = useState<string>('')
  const [manualConfigVisible, setManualConfigVisible] = useState<boolean>(false)
  const [reExecuteMode, setReExecuteMode] = useState<boolean>(false)
  const [reExecuteSQL, setReExecuteSQL] = useState<string>('')
  const [reExecutingId, setReExecutingId] = useState<number | null>(null)

  const loadTasks = async () => {
    setLoading(true)
    try {
      const response = await samplingTaskApi.getAllTasks()
      if (response.code === 200) {
        // 按创建时间倒序排列
        const sortedTasks = (response.data || []).sort((a, b) => {
          const timeA = new Date(a.created_at || 0).getTime()
          const timeB = new Date(b.created_at || 0).getTime()
          return timeB - timeA
        })
        setTasks(sortedTasks)
      } else {
        message.error(response.message || '加载抽样任务失败')
      }
    } catch (error) {
      message.error('加载抽样任务失败')
    } finally {
      setLoading(false)
    }
  }

  const loadDataSources = async () => {
    try {
      const response = await dataSourceApi.getList()
      if (response.code === 200) {
        setDataSources(response.data)
      }
    } catch (error) {
      message.error('加载数据源失败')
    }
  }

  const loadLLMConfigs = async () => {
    try {
      const response = await llmApi.getConfigs()
      if (response.code === 200) {
        setLLMConfigs(response.data.filter((c: LLMConfig) => c.is_active))
      }
    } catch (error) {
      console.error('加载LLM配置失败', error)
    }
  }

  useEffect(() => {
    loadTasks()
    loadDataSources()
    loadLLMConfigs()
  }, [])

  const handleDataSourceChange = async (dataSourceId: number, index: number) => {
    try {
      const response = await dataSourceApi.getTables(dataSourceId)
      if (response.code === 200) {
        const currentTableSources = form.getFieldValue('table_sources') || []
        const newTableSources = [...currentTableSources]
        newTableSources[index].table_name = undefined
        const tableNames = response.data.map(table => table.table_name)
        setTables(tableNames)
      }
    } catch (error) {
      message.error('获取表列表失败')
    }
  }

  const handleTableChange = async (tableName: string, index: number) => {
    const dataSourceId = form.getFieldValue(['table_sources', index, 'data_source_id'])
    if (dataSourceId && tableName) {
      try {
        const response = await dataSourceApi.getFields(dataSourceId, tableName)
        if (response.code === 200) {
          setFields(response.data)
        }
      } catch (error) {
        message.error('获取字段信息失败')
      }
    }
  }

  const openModal = () => {
    setFields([])
    setParseResult(null)
    setGeneratedSQL('')
    setEditedSQL('')
    form.resetFields()
    form.setFieldsValue({
      sample_count: 100,
      table_sources: [{ data_source_id: undefined, table_name: undefined, join_type: 'left', join_on: '' }],
      filters: [],
    })
    setModalVisible(true)
  }

  const closeModal = () => {
    setModalVisible(false)
    form.resetFields()
    setFields([])
    setParseResult(null)
  }

  // 智能解析
  const handleSmartParse = async () => {
    const llmConfigId = form.getFieldValue('llm_config_id')
    const description = form.getFieldValue('description')

    if (!llmConfigId) {
      message.warning('请先选择LLM模型')
      return
    }
    if (!description) {
      message.warning('请输入自然语言描述')
      return
    }

    setParsing(true)
    try {
      const response = await llmApi.smartParse({
        query: description,
        llm_config_id: llmConfigId,
        data_source_ids: dataSources.map(ds => ds.id),
      })

      if (response.code === 200) {
        setParseResult(response.data)
        message.success('智能解析成功')
      } else {
        message.error(response.message || '智能解析失败')
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '智能解析失败')
    } finally {
      setParsing(false)
    }
  }

  // 生成SQL语句
  const generateSQLFromParseResult = (result: SmartParseResult, sampleCount?: number): string => {
    if (!result || !result.table_sources || result.table_sources.length === 0) {
      return ''
    }

    // 为每个表生成别名
    const tableAliases: { [key: string]: string } = {}
    result.table_sources.forEach((ts, index) => {
      tableAliases[ts.table_name] = `t${index + 1}`
    })

    // 构建SELECT子句（使用具体字段名，降级使用*）
    const selectFields: string[] = []
    result.table_sources.forEach(ts => {
      const alias = tableAliases[ts.table_name]
      if (ts.selected_fields && ts.selected_fields.length > 0) {
        ts.selected_fields.forEach(field => {
          selectFields.push(`${alias}.\`${field}\``)
        })
      } else {
        selectFields.push(`${alias}.*`)
      }
    })
    const selectClause = `SELECT ${selectFields.join(', ')}`

    // 构建FROM子句
    const mainTable = result.table_sources[0].table_name
    const mainAlias = tableAliases[mainTable]
    let fromClause = `FROM \`${mainTable}\` AS ${mainAlias}`

    // 构建JOIN子句（ON条件使用别名）
    for (let i = 1; i < result.table_sources.length; i++) {
      const ts = result.table_sources[i]
      const alias = tableAliases[ts.table_name]
      const joinType = ts.join_type?.toUpperCase() || 'LEFT'
      let joinOn = ts.join_on || ''
      // 将JOIN条件中的表名替换为别名
      for (const [tableName, tableAlias] of Object.entries(tableAliases)) {
        const regex = new RegExp(`\\b${tableName}\\b`, 'g')
        joinOn = joinOn.replace(regex, tableAlias)
      }
      fromClause += `\n${joinType} JOIN \`${ts.table_name}\` AS ${alias} ON ${joinOn}`
    }

    // 构建WHERE子句（使用别名）
    let whereClause = ''
    if (result.filters && result.filters.length > 0) {
      const conditions = result.filters.map(filter => {
        let field = filter.field
        // trim()防止LLM返回的operator包含前后空格导致分支判断失败
        const operator = filter.operator.trim().toUpperCase()
        const value = filter.value
        const fieldParts = field.split('.')
        if (fieldParts.length === 2) {
          const tableName = fieldParts[0]
          const fieldName = fieldParts[1]
          const alias = tableAliases[tableName]
          field = `${alias}.\`${fieldName}\``
        } else {
          const alias = Object.values(tableAliases)[0]
          field = `${alias}.\`${field}\``
        }

        // 将value统一解析为字符串数组，兼容LLM返回的各种非标准格式
        const parseValues = (raw: any): string[] => {
          if (Array.isArray(raw)) {
            return raw.map((v: any) => String(v).trim())
          }
          if (typeof raw === 'string') {
            const trimmed = raw.trim()
            // 优先按 AND 分隔（BETWEEN场景）
            if (trimmed.includes(' AND ')) {
              return trimmed.split(' AND ').map(v => v.trim())
            }
            // 按逗号分隔时需注意：日期时间值中不应包含逗号，
            // 只有在逗号后跟的是日期格式(如2025-)时才视为分隔符
            if (trimmed.includes(',')) {
              const parts = trimmed.split(',')
              const result: string[] = []
              let current = parts[0].trim()
              for (let i = 1; i < parts.length; i++) {
                const part = parts[i].trim()
                // 如果当前部分以数字开头（如日期格式的年份），视为新值
                if (/^\d{4}-/.test(part) || /^\d/.test(part) && current.length > 10) {
                  result.push(current)
                  current = part
                } else {
                  current += ',' + parts[i]
                }
              }
              result.push(current)
              return result
            }
            return [trimmed]
          }
          if (raw !== undefined && raw !== null) {
            return [String(raw)]
          }
          return []
        }

        let valueStr = ''
        if (operator === 'IN') {
          const values = parseValues(value)
          if (values.length > 0) {
            valueStr = `(${values.map(v => `'${v}'`).join(', ')})`
          } else {
            valueStr = `('')`
          }
        } else if (operator === 'BETWEEN') {
          const values = parseValues(value)
          if (values.length >= 2) {
            valueStr = `'${values[0]}' AND '${values[1]}'`
          } else if (values.length === 1) {
            // 降级：只有一个值时使用等号
            return `${field} = '${values[0]}'`
          } else {
            valueStr = `'' AND ''`
          }
        } else {
          valueStr = `'${value}'`
        }

        return `${field} ${operator} ${valueStr}`
      })
      whereClause = `WHERE ${conditions.join(' AND ')}`
    }

    // 构建完整SQL
    let sql = `${selectClause}\n${fromClause}`
    if (whereClause) {
      sql += `\n${whereClause}`
    }
    sql += `\nLIMIT ${sampleCount || 100}`

    return sql
  }

  // 使用解析结果填充表单
  const applyParseResult = () => {
    if (!parseResult) return

    // 生成SQL，使用表单中的抽样数量而非parseResult中的值
    const formSampleCount = form.getFieldValue('sample_count')
    const sql = generateSQLFromParseResult(parseResult, formSampleCount)
    setGeneratedSQL(sql)
    setEditedSQL(sql)
    setIsEditingSQL(false)

    // 不覆盖sample_count，保留用户在页面上填写的抽样数量
    form.setFieldsValue({
      table_sources: parseResult.table_sources.map((ts) => ({
        data_source_id: parseResult.data_source_id,
        table_name: ts.table_name,
        join_type: ts.join_type || 'left',
        join_on: ts.join_on || '',
      })),
      filters: parseResult.filters,
    })

    // 加载字段列表
    if (parseResult.table_sources.length > 0) {
      handleTableChange(parseResult.table_sources[0].table_name, 0)
    }

    message.success('已应用解析结果')
  }

  const handleSave = async () => {
    try {
      const values = await form.validateFields()
      setLoading(true)

      const customSQL = editedSQL || generatedSQL
      const tableSources = values.table_sources || []

      // 智能解析模式：有custom_sql时，table_sources可以为空
      // 手动配置模式：没有custom_sql时，table_sources必须有值
      if (!customSQL && tableSources.length === 0) {
        message.warning('请使用智能解析生成SQL，或填写手动配置')
        setLoading(false)
        return
      }

      const taskData = {
        name: values.name,
        description: values.description,
        sample_count: values.sample_count,
        table_sources: tableSources,
        filters: values.filters || [],
        custom_sql: customSQL,
        strategy: values.strategy || 'auto',
      }

      await samplingTaskApi.createTask(taskData)
      message.success('创建成功')

      closeModal()
      loadTasks()
    } catch (error) {
      message.error('保存失败')
    } finally {
      setLoading(false)
    }
  }

  const handleDelete = async (id: number) => {
    try {
      await samplingTaskApi.deleteTask(id)
      message.success('删除成功')
      loadTasks()
    } catch (error) {
      message.error('删除失败')
    }
  }

  const handleExecute = async (id: number) => {
    setExecutingId(id)
    try {
      const response = await samplingTaskApi.executeTask(id)
      if (response.code === 200) {
        message.success('抽样执行成功')
        loadTasks()
      } else {
        message.error(response.message || '抽样执行失败')
      }
    } catch (error) {
      message.error('抽样执行失败')
    } finally {
      setExecutingId(null)
    }
  }

  // 重新执行抽样任务
  const handleReExecute = async () => {
    // 验证SQL不为空
    if (!reExecuteSQL || reExecuteSQL.trim() === '') {
      message.warning('SQL语句不能为空')
      return
    }

    if (!selectedTask) {
      message.error('未选择任务')
      return
    }

    setReExecutingId(selectedTask.id)
    try {
      console.log('开始重新执行任务:', selectedTask.id, 'SQL:', reExecuteSQL)
      const response = await samplingTaskApi.reExecuteTask(selectedTask.id, reExecuteSQL)
      if (response.code === 200) {
        message.success('重新执行成功')
        // 关闭详情弹窗和编辑模式
        setDetailVisible(false)
        setReExecuteMode(false)
        setReExecuteSQL('')
        // 刷新任务列表
        loadTasks()
      } else {
        message.error(response.message || '重新执行失败')
        console.error('重新执行失败:', response.message)
      }
    } catch (error: any) {
      console.error('重新执行异常:', error)
      message.error(error.response?.data?.message || '重新执行失败')
    } finally {
      setReExecutingId(null)
    }
  }

  const handleExport = async (id: number) => {
    try {
      const blob = await samplingTaskApi.exportExcel(id)
      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `sampling_result_${id}.xlsx`
      document.body.appendChild(a)
      a.click()
      window.URL.revokeObjectURL(url)
      document.body.removeChild(a)
      message.success('导出成功')
    } catch (error) {
      message.error('导出失败')
    }
  }

  // 查看任务详情
  const handleViewDetail = (task: SamplingTask) => {
    setSelectedTask(task)
    setDetailVisible(true)
  }

  const getDataSourceName = (dataSourceId: number) => {
    const dataSource = dataSources.find(ds => ds.id === dataSourceId)
    return dataSource?.name || `数据源 ${dataSourceId}`
  }

  const getStatusTag = (status: string) => {
    const statusMap: Record<string, { color: string; text: string }> = {
      pending: { color: 'default', text: '待执行' },
      running: { color: 'processing', text: '执行中' },
      completed: { color: 'success', text: '已完成' },
      failed: { color: 'error', text: '失败' },
    }
    const statusInfo = statusMap[status] || { color: 'default', text: status }
    return <Tag color={statusInfo.color}>{statusInfo.text}</Tag>
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 50,
      render: (id: number) => (
        <Tag color="blue" style={{ fontWeight: 500 }}>#{id}</Tag>
      ),
    },
    {
      title: '任务名称',
      dataIndex: 'name',
      key: 'name',
      width: 250,
      render: (name: string) => (
        <div style={{ fontWeight: 500, color: '#262626' }}>{name}</div>
      ),
    },
    {
      title: '抽样数量',
      dataIndex: 'sample_count',
      key: 'sample_count',
      width: 100,
      render: (count: number) => <Tag color="purple">{count} 条</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => getStatusTag(status),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (text: string) => {
        const date = new Date(text)
        return (
          <div style={{ fontSize: '13px', color: '#595959' }}>
            <div style={{ fontWeight: 500 }}>{date.toLocaleDateString('zh-CN')}</div>
            <div style={{ fontSize: '12px', color: '#8c8c8c' }}>{date.toLocaleTimeString('zh-CN')}</div>
          </div>
        )
      },
    },
    {
      title: '操作',
      key: 'action',
      width: 320,
      fixed: 'right' as const,
      render: (_: any, record: SamplingTask) => (
        <Space size="small">
          <Tooltip title="查看任务详情">
            <Button type="default" size="small" icon={<EyeOutlined />} onClick={() => handleViewDetail(record)} style={{ borderRadius: 6 }}>详情</Button>
          </Tooltip>
          <Tooltip title="执行抽样任务">
            <Button type="primary" size="small" icon={<PlayCircleOutlined />} loading={executingId === record.id} onClick={() => handleExecute(record.id)} disabled={record.status === 'running'} style={{ borderRadius: 6 }}>执行</Button>
          </Tooltip>
          {record.status === 'completed' && (
            <>
              <Tooltip title="导出结果为Excel">
                <Button type="default" size="small" icon={<DownloadOutlined />} onClick={() => handleExport(record.id)} style={{ borderRadius: 6 }}>导出</Button>
              </Tooltip>
            </>
          )}
          <Popconfirm title="确认删除" description="确定要删除这个抽样任务吗？" onConfirm={() => handleDelete(record.id)} okText="确定" cancelText="取消" okButtonProps={{ danger: true }}>
            <Tooltip title="删除抽样任务">
              <Button type="default" size="small" danger icon={<DeleteOutlined />} style={{ borderRadius: 6 }}>删除</Button>
            </Tooltip>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div className="fade-in">
      <Card
        title={
          <div style={{ display: 'flex', alignItems: 'center', fontSize: '18px', fontWeight: 600 }}>
            <ExperimentOutlined style={{ marginRight: 12, color: '#722ed1', fontSize: 22 }} />
            抽样任务管理
          </div>
        }
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={() => openModal()} size="large" style={{ borderRadius: 8, fontWeight: 500 }}>创建抽样任务</Button>
        }
      >
        <Table columns={columns} dataSource={tasks} loading={loading} rowKey="id" pagination={{ pageSize: 10, showSizeChanger: true, showTotal: (total) => <span style={{ color: '#595959' }}>共 <span style={{ color: '#1890ff', fontWeight: 600 }}>{total}</span> 条数据</span>, pageSizeOptions: ['10', '20', '50', '100'], showQuickJumper: true }} scroll={{ x: 1200 }} />
      </Card>

      <Modal
        title={<div style={{ display: 'flex', alignItems: 'center', fontSize: 18, fontWeight: 600 }}><PlusOutlined style={{ marginRight: 8, color: '#52c41a' }} />创建抽样任务</div>}
        open={modalVisible}
        onOk={handleSave}
        onCancel={closeModal}
        confirmLoading={loading}
        width={1100}
        okText="创建"
        cancelText="取消"
        okButtonProps={{ style: { borderRadius: 6 } }}
        cancelButtonProps={{ style: { borderRadius: 6 } }}
      >
        <div style={{ marginBottom: 12, padding: '6px 12px', background: 'rgba(24, 144, 255, 0.06)', borderRadius: 6, fontSize: 13, color: '#595959', display: 'flex', alignItems: 'center' }}>
          <InfoCircleOutlined style={{ marginRight: 6, color: '#1890ff' }} />
          支持自然语言描述抽样需求，系统将智能解析并生成抽样配置
        </div>

        <Form form={form} layout="vertical">
          <Row gutter={12}>
            <Col span={10}>
              <Form.Item label="任务名称" name="name" rules={[{ required: true, message: '请输入任务名称' }]}>
                <Input placeholder="请输入任务名称" />
              </Form.Item>
            </Col>
            <Col span={7}>
              <Form.Item label="抽样数量" name="sample_count" rules={[{ required: true, message: '请输入抽样数量' }]}>
                <InputNumber placeholder="数量" min={1} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={7}>
              <Form.Item label="抽样策略" name="strategy" initialValue="auto" tooltip="自动模式会根据数据量智能选择最优策略">
                <Select placeholder="请选择">
                  <Option value="auto">自动选择</Option>
                  <Option value="offset">偏移量方式</Option>
                  <Option value="primary_key">主键范围方式</Option>
                  <Option value="random_id">随机ID方式</Option>
                </Select>
              </Form.Item>
            </Col>
          </Row>

          <Divider style={{ margin: '0 0 16px 0' }}>
            <RobotOutlined style={{ marginRight: 8, color: '#722ed1' }} />
            智能解析模式
          </Divider>

          <Row gutter={16}>
            <Col span={8}>
              <Form.Item label="选择模型" name="llm_config_id">
                <Select placeholder="请选择LLM模型" allowClear>
                  {llmConfigs.map(config => (
                    <Option key={config.id} value={config.id}>{config.name} ({config.model_name})</Option>
                  ))}
                </Select>
              </Form.Item>
            </Col>
            <Col span={16}>
              <Form.Item label="自然语言描述" name="description">
                <Input placeholder="例如：抽取北京市海淀区新注册的软件企业50家" />
              </Form.Item>
            </Col>
          </Row>

          <Form.Item>
            <Button type="primary" icon={<ThunderboltOutlined />} onClick={handleSmartParse} loading={parsing} style={{ borderRadius: 6 }}>
              智能解析
            </Button>
          </Form.Item>

          {parseResult && (
            <Card size="small" style={{ marginBottom: 16, background: '#f6ffed', borderColor: '#b7eb8f' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                <span style={{ fontWeight: 600, color: '#52c41a' }}>解析结果预览</span>
                <Button type="link" size="small" onClick={applyParseResult}>应用解析结果</Button>
              </div>
              <Descriptions size="small" column={2}>
                <Descriptions.Item label="数据源">{getDataSourceName(parseResult.data_source_id)}</Descriptions.Item>
                <Descriptions.Item label="抽样数量">{form.getFieldValue('sample_count') || parseResult.sample_count}</Descriptions.Item>
                <Descriptions.Item label="表名" span={2}>{parseResult.table_sources?.map(ts => ts.table_name).join(', ')}</Descriptions.Item>
                {parseResult.filters && parseResult.filters.length > 0 && (
                  <Descriptions.Item label="筛选条件" span={2}>
                    {parseResult.filters.map((f, i) => (
                      <Tag key={i} color="blue" style={{ marginBottom: 4 }}>{f.field} {f.operator} {String(f.value)}</Tag>
                    ))}
                  </Descriptions.Item>
                )}
                {parseResult.explanation && (
                  <Descriptions.Item label="解析说明" span={2}>
                    <span style={{ color: '#595959' }}>{parseResult.explanation}</span>
                  </Descriptions.Item>
                )}
              </Descriptions>
            </Card>
          )}

          {generatedSQL && (
            <Card 
              size="small" 
              style={{ marginBottom: 16, background: '#f0f5ff', borderColor: '#adc6ff' }}
              title={
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontWeight: 600, color: '#1890ff' }}>生成的 SQL</span>
                  <Button 
                    type="link" 
                    size="small" 
                    onClick={() => setIsEditingSQL(!isEditingSQL)}
                  >
                    {isEditingSQL ? '保存' : '编辑 SQL'}
                  </Button>
                </div>
              }
            >
              {isEditingSQL ? (
                <Input.TextArea
                  value={editedSQL}
                  onChange={(e) => setEditedSQL(e.target.value)}
                  rows={10}
                  style={{ 
                    fontFamily: 'Consolas, Monaco, "Courier New", monospace',
                    fontSize: 13,
                    lineHeight: 1.6,
                    background: '#fafafa'
                  }}
                  placeholder="请输入或编辑 SQL 语句..."
                />
              ) : (
                <pre style={{ 
                  background: '#fafafa', 
                  padding: 12, 
                  borderRadius: 4,
                  fontFamily: 'Consolas, Monaco, "Courier New", monospace',
                  fontSize: 13,
                  lineHeight: 1.6,
                  whiteSpace: 'pre-wrap',
                  wordBreak: 'break-all',
                  margin: 0,
                  color: '#262626'
                }}>
                  {editedSQL || generatedSQL}
                </pre>
              )}
            </Card>
          )}

          <Collapse 
            activeKey={manualConfigVisible ? ['1'] : []} 
            onChange={(keys) => setManualConfigVisible(keys.includes('1'))}
            style={{ marginBottom: 16 }}
          >
            <Collapse.Panel 
              header={<span style={{ fontWeight: 500 }}>手动配置</span>} 
              key="1"
            >
              <Form.List name="table_sources">
                {(tableSourceFields, { add, remove }) => (
                  <>
                    {tableSourceFields.map(({ key, name, ...restField }) => (
                      <Card key={key} size="small" style={{ marginBottom: 16 }} title={`数据表 ${name + 1}`} extra={tableSourceFields.length > 1 && <Button type="link" danger onClick={() => remove(name)}>删除</Button>}>
                        <Row gutter={16}>
                          <Col span={8}>
                            <Form.Item {...restField} name={[name, 'data_source_id']} label="数据源" rules={[{ required: true, message: '请选择数据源' }]}>
                              <Select placeholder="请选择数据源" onChange={(value) => handleDataSourceChange(value, name)}>
                                {dataSources.map(dataSource => (
                                  <Option key={dataSource.id} value={dataSource.id}>{dataSource.name}</Option>
                                ))}
                              </Select>
                            </Form.Item>
                          </Col>
                          <Col span={8}>
                            <Form.Item {...restField} name={[name, 'table_name']} label="表名" rules={[{ required: true, message: '请选择表名' }]}>
                              <Select placeholder="请选择表名" onChange={(value) => handleTableChange(value, name)}>
                                {tables.map(table => (
                                  <Option key={table} value={table}>{table}</Option>
                                ))}
                              </Select>
                            </Form.Item>
                          </Col>
                          <Col span={8}>
                            <Form.Item {...restField} name={[name, 'join_type']} label="连接类型" rules={[{ required: true, message: '请选择连接类型' }]}>
                              <Select placeholder="请选择连接类型">
                                {JOIN_TYPES.map(jt => (
                                  <Option key={jt.value} value={jt.value}>{jt.label}</Option>
                                ))}
                              </Select>
                            </Form.Item>
                          </Col>
                        </Row>
                        {name > 0 && (
                          <Form.Item {...restField} name={[name, 'join_on']} label="连接条件" rules={[{ required: true, message: '请输入连接条件' }]}>
                            <Input placeholder="例如：t1.id = t2.company_id" />
                          </Form.Item>
                        )}
                      </Card>
                    ))}
                    <Form.Item>
                      <Button type="dashed" onClick={() => add({ data_source_id: undefined, table_name: undefined, join_type: 'left', join_on: '' })} block icon={<PlusOutlined />}>添加数据表</Button>
                    </Form.Item>
                  </>
                )}
              </Form.List>

              <Divider orientation="left">筛选条件（可选）</Divider>

              <Form.List name="filters">
                {(filterFields, { add, remove }) => (
                  <>
                    {filterFields.map(({ key, name, ...restField }) => (
                      <Row key={key} gutter={16} style={{ marginBottom: 16 }}>
                        <Col span={6}>
                          <Form.Item {...restField} name={[name, 'field']} label="字段" rules={[{ required: true, message: '请选择字段' }]}>
                            <Select placeholder="请选择字段" disabled={fields.length === 0}>
                              {fields.length > 0 && fields.map(field => (
                                <Option key={field.field_name} value={field.field_name}>{field.field_name}</Option>
                              ))}
                            </Select>
                          </Form.Item>
                        </Col>
                        <Col span={5}>
                          <Form.Item {...restField} name={[name, 'operator']} label="操作符" rules={[{ required: true, message: '请选择操作符' }]}>
                            <Select placeholder="请选择操作符">
                              {OPERATORS.map(op => (
                                <Option key={op.value} value={op.value}>{op.label}</Option>
                              ))}
                            </Select>
                          </Form.Item>
                        </Col>
                        <Col span={10}>
                          <Form.Item {...restField} name={[name, 'value']} label="值" rules={[{ required: true, message: '请输入值' }]}>
                            <Input placeholder="请输入值" />
                          </Form.Item>
                        </Col>
                        <Col span={3}>
                          <Form.Item label=" ">
                            <Button type="default" danger icon={<MinusCircleOutlined />} onClick={() => remove(name)} disabled={filterFields.length === 1}>删除</Button>
                          </Form.Item>
                        </Col>
                      </Row>
                    ))}
                    <Form.Item>
                      <Button type="dashed" onClick={() => add()} block icon={<PlusOutlined />} disabled={fields.length === 0}>添加筛选条件</Button>
                    </Form.Item>
                  </>
                )}
              </Form.List>
            </Collapse.Panel>
          </Collapse>
        </Form>
      </Modal>

      {/* 任务详情模态框 */}
      <Modal
        title={<div style={{ display: 'flex', alignItems: 'center', fontSize: 18, fontWeight: 600 }}><EyeOutlined style={{ marginRight: 8, color: '#1890ff' }} />任务详情</div>}
        open={detailVisible}
        onCancel={() => {
          setDetailVisible(false)
          setReExecuteMode(false)
          setReExecuteSQL('')
        }}
        footer={
          reExecuteMode ? (
            // 编辑模式下显示取消和重新执行按钮
            [
              <Button 
                key="cancel" 
                onClick={() => {
                  setReExecuteMode(false)
                  setReExecuteSQL('')
                }} 
                style={{ borderRadius: 6 }}
              >
                取消
              </Button>,
              <Button 
                key="reexecute" 
                type="primary" 
                icon={<PlayCircleOutlined />}
                loading={reExecutingId === selectedTask?.id}
                onClick={handleReExecute}
                style={{ borderRadius: 6 }}
                disabled={!reExecuteSQL || reExecuteSQL.trim() === ''}
              >
                重新执行
              </Button>
            ]
          ) : (
            // 非编辑模式下的按钮
            [
              (selectedTask?.status === 'completed' || selectedTask?.status === 'failed') && (
                <Button 
                  key="edit-reexecute" 
                  type="primary" 
                  icon={<PlayCircleOutlined />}
                  onClick={() => {
                    setReExecuteMode(true)
                    // 设置初始SQL为当前任务的custom_sql,如果没有则为空
                    setReExecuteSQL(selectedTask?.custom_sql || '')
                  }}
                  style={{ borderRadius: 6 }}
                >
                  编辑并重新执行
                </Button>
              ),
              selectedTask?.status === 'completed' && (
                <Button key="export" icon={<DownloadOutlined />} onClick={() => selectedTask && handleExport(selectedTask.id)} style={{ borderRadius: 6 }}>
                  导出Excel
                </Button>
              ),
              <Button key="close" onClick={() => {
                setDetailVisible(false)
                setReExecuteMode(false)
                setReExecuteSQL('')
              }} style={{ borderRadius: 6 }}>关闭</Button>
            ]
          )
        }
        width={900}
      >
        {selectedTask && (
          <div>
            <Card size="small" title={<span style={{ fontWeight: 600 }}>基本信息</span>} style={{ marginBottom: 16 }}>
              <Descriptions column={2} size="small">
                <Descriptions.Item label="任务名称" labelStyle={{ fontWeight: 500 }}>{selectedTask.name}</Descriptions.Item>
                <Descriptions.Item label="状态" labelStyle={{ fontWeight: 500 }}>{getStatusTag(selectedTask.status)}</Descriptions.Item>
                <Descriptions.Item label="抽样数量" labelStyle={{ fontWeight: 500 }}><Tag color="purple">{selectedTask.sample_count} 条</Tag></Descriptions.Item>
                <Descriptions.Item label="抽样策略" labelStyle={{ fontWeight: 500 }}>
                  <Tag color={selectedTask.strategy === 'primary_key' || selectedTask.strategy === 'random_id' ? 'green' : selectedTask.strategy === 'offset' ? 'blue' : 'default'}>
                    {selectedTask.strategy === 'primary_key' ? '主键范围' : selectedTask.strategy === 'random_id' ? '随机ID' : selectedTask.strategy === 'offset' ? '偏移量' : '自动选择'}
                  </Tag>
                </Descriptions.Item>
                <Descriptions.Item label="创建时间" labelStyle={{ fontWeight: 500 }}>{new Date(selectedTask.created_at).toLocaleString('zh-CN')}</Descriptions.Item>
                {selectedTask.description && (
                  <Descriptions.Item label="描述" span={2} labelStyle={{ fontWeight: 500 }}>{selectedTask.description}</Descriptions.Item>
                )}
              </Descriptions>
            </Card>

            {selectedTask.table_sources && selectedTask.table_sources.length > 0 && (
              <Card size="small" title={<span style={{ fontWeight: 600 }}>数据表配置</span>} style={{ marginBottom: 16 }}>
                {selectedTask.table_sources.map((ts, index) => (
                  <Descriptions key={index} column={2} size="small" style={{ marginBottom: index < selectedTask.table_sources!.length - 1 ? 16 : 0 }}>
                    <Descriptions.Item label="数据源" labelStyle={{ fontWeight: 500 }}>{getDataSourceName(ts.data_source_id)}</Descriptions.Item>
                    <Descriptions.Item label="表名" labelStyle={{ fontWeight: 500 }}>{ts.table_name}</Descriptions.Item>
                    <Descriptions.Item label="连接类型" labelStyle={{ fontWeight: 500 }}>
                      <Tag color={ts.join_type === 'left' ? 'blue' : ts.join_type === 'inner' ? 'green' : 'orange'}>
                        {ts.join_type === 'left' ? '左连接' : ts.join_type === 'inner' ? '内连接' : '右连接'}
                      </Tag>
                    </Descriptions.Item>
                    {ts.join_on && (
                      <Descriptions.Item label="连接条件" labelStyle={{ fontWeight: 500 }}>
                        <code style={{ background: '#f5f5f5', padding: '2px 6px', borderRadius: 4, fontSize: '12px' }}>{ts.join_on}</code>
                      </Descriptions.Item>
                    )}
                  </Descriptions>
                ))}
              </Card>
            )}

            {selectedTask.filters && (() => {
              try {
                const filters = typeof selectedTask.filters === 'string' ? JSON.parse(selectedTask.filters) : selectedTask.filters
                if (Array.isArray(filters) && filters.length > 0) {
                  return (
                    <Card size="small" title={<span style={{ fontWeight: 600 }}>筛选条件</span>} style={{ marginBottom: 16 }}>
                      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                        {filters.map((filter: any, index: number) => (
                          <Tag key={index} color="blue" style={{ marginBottom: 4 }}>
                            {filter.field} {filter.operator} {String(filter.value)}
                          </Tag>
                        ))}
                      </div>
                    </Card>
                  )
                }
              } catch {
                // 解析失败则忽略
              }
              return null
            })()}

            {selectedTask.status === 'completed' && selectedTask.result && (
              <Card size="small" title={<span style={{ fontWeight: 600 }}>执行结果</span>}>
                <pre style={{ background: '#f5f5f5', padding: 16, borderRadius: 8, maxHeight: 300, overflow: 'auto', fontSize: '13px', lineHeight: 1.6, color: '#262626', margin: 0 }}>
                  {(() => {
                    try {
                      return JSON.stringify(JSON.parse(selectedTask.result), null, 2)
                    } catch {
                      return selectedTask.result
                    }
                  })()}
                </pre>
              </Card>
            )}

            {selectedTask.status === 'failed' && (
              <Alert message="任务执行失败" description="请检查任务配置或联系管理员" type="error" showIcon style={{ marginTop: 16 }} />
            )}

            {/* 重新执行SQL编辑器 */}
            {reExecuteMode && (
              <Card 
                size="small" 
                title={<span style={{ fontWeight: 600, color: '#1890ff' }}>编辑 SQL 语句</span>}
                style={{ marginTop: 16, background: '#f0f5ff', borderColor: '#adc6ff' }}
              >
                <div style={{ marginBottom: 8, color: '#595959', fontSize: 13 }}>
                  <InfoCircleOutlined style={{ marginRight: 6 }} />
                  编辑SQL语句后点击"重新执行"按钮
                </div>
                <Input.TextArea
                  value={reExecuteSQL}
                  onChange={(e) => setReExecuteSQL(e.target.value)}
                  rows={12}
                  style={{ 
                    fontFamily: 'Consolas, Monaco, "Courier New", monospace',
                    fontSize: 13,
                    lineHeight: 1.6,
                    background: '#fafafa'
                  }}
                  placeholder="请输入或编辑 SQL 语句..."
                />
              </Card>
            )}
          </div>
        )}
      </Modal>
    </div>
  )
}
