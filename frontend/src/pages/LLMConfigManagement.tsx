import { useState, useEffect } from 'react'
import { Table, Button, Modal, Form, Input, Select, message, Space, Popconfirm, Card, Tag, Row, Col, InputNumber, Switch, Tooltip } from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined, ApiOutlined, RobotOutlined, CheckCircleOutlined, CloseCircleOutlined } from '@ant-design/icons'
import { llmApi } from '../api/llm'
import type { LLMConfig, LLMConfigRequest, LLMProviderInfo } from '../types'

const { Option } = Select

export default function LLMConfigManagement() {
  const [configs, setConfigs] = useState<LLMConfig[]>([])
  const [providers, setProviders] = useState<LLMProviderInfo[]>([])
  const [selectedProvider, setSelectedProvider] = useState<string>('')
  const [loading, setLoading] = useState(false)
  const [modalVisible, setModalVisible] = useState(false)
  const [editingConfig, setEditingConfig] = useState<LLMConfig | null>(null)
  const [testingId, setTestingId] = useState<number | null>(null)
  const [form] = Form.useForm()

  // 加载配置列表
  const loadConfigs = async () => {
    setLoading(true)
    try {
      const response = await llmApi.getConfigs()
      if (response.code === 200) {
        setConfigs(response.data)
      } else {
        message.error(response.message || '加载配置失败')
      }
    } catch (error) {
      message.error('加载配置失败')
    } finally {
      setLoading(false)
    }
  }

  // 加载提供商信息
  const loadProviders = async () => {
    try {
      const response = await llmApi.getProviders()
      if (response.code === 200) {
        setProviders(response.data)
      }
    } catch (error) {
      message.error('加载提供商信息失败')
    }
  }

  useEffect(() => {
    loadConfigs()
    loadProviders()
  }, [])

  // 打开新增/编辑弹窗
  const openModal = (config?: LLMConfig) => {
    if (config) {
      setEditingConfig(config)
      form.setFieldsValue({
        name: config.name,
        provider: config.provider,
        api_key: '',
        api_endpoint: config.api_endpoint,
        model_name: config.model_name,
        temperature: config.temperature,
        max_tokens: config.max_tokens,
        is_active: config.is_active,
      })
    } else {
      setEditingConfig(null)
      form.resetFields()
      form.setFieldsValue({
        temperature: 0.7,
        max_tokens: 4096,
        is_active: true,
      })
    }
    setModalVisible(true)
  }

  // 关闭弹窗
  const closeModal = () => {
    setModalVisible(false)
    setEditingConfig(null)
    form.resetFields()
  }

  // 保存配置
  const handleSave = async () => {
    try {
      const values = await form.validateFields()
      setLoading(true)

      const data: LLMConfigRequest = {
        name: values.name,
        provider: values.provider,
        api_key: values.api_key,
        api_endpoint: values.api_endpoint,
        model_name: values.model_name,
        temperature: values.temperature,
        max_tokens: values.max_tokens,
        is_active: values.is_active,
      }

      if (editingConfig) {
        await llmApi.updateConfig(editingConfig.id, data)
        message.success('更新成功')
      } else {
        await llmApi.createConfig(data)
        message.success('创建成功')
      }

      closeModal()
      loadConfigs()
    } catch (error: any) {
      message.error(error.response?.data?.message || '保存失败')
    } finally {
      setLoading(false)
    }
  }

  // 删除配置
  const handleDelete = async (id: number) => {
    try {
      await llmApi.deleteConfig(id)
      message.success('删除成功')
      loadConfigs()
    } catch (error) {
      message.error('删除失败')
    }
  }

  // 测试配置
  const handleTest = async (id: number) => {
    setTestingId(id)
    try {
      const response = await llmApi.testConfig(id)
      if (response.code === 200) {
        message.success('连接测试成功')
      } else {
        message.error(response.message || '连接测试失败')
      }
    } catch (error: any) {
      message.error(error.response?.data?.message || '连接测试失败')
    } finally {
      setTestingId(null)
    }
  }

  // 获取提供商名称
  const getProviderLabel = (value: string) => {
    const provider = providers.find(p => p.value === value)
    return provider?.label || value
  }

  // 获取选中提供商的模型列表
  const getProviderModels = () => {
    const provider = selectedProvider || form.getFieldValue('provider')
    const info = providers.find(p => p.value === provider)
    return info?.models || []
  }

  // 提供商变化处理
  const handleProviderChange = (value: string) => {
    setSelectedProvider(value)
    form.setFieldsValue({ model_name: undefined, api_endpoint: '' })
  }

  // 获取选中提供商的默认端点
  const getDefaultEndpoint = () => {
    const provider = form.getFieldValue('provider')
    const info = providers.find(p => p.value === provider)
    return info?.default_url || ''
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
      render: (id: number) => (
        <Tag color="blue" style={{ fontWeight: 500 }}>#{id}</Tag>
      ),
    },
    {
      title: '配置名称',
      dataIndex: 'name',
      key: 'name',
      width: 300,
      render: (name: string) => (
        <div style={{ fontWeight: 500, color: '#262626' }}>{name}</div>
      ),
    },
    {
      title: '提供商',
      dataIndex: 'provider',
      key: 'provider',
      width: 120,
      render: (provider: string) => (
        <Tag color="purple">{getProviderLabel(provider)}</Tag>
      ),
    },
    {
      title: '模型',
      dataIndex: 'model_name',
      key: 'model_name',
      width: 150,
      render: (model: string) => (
        <Tag color="cyan">{model}</Tag>
      ),
    },
    {
      title: '状态',
      dataIndex: 'is_active',
      key: 'is_active',
      width: 100,
      render: (active: boolean) => (
        active 
          ? <Tag color="success" icon={<CheckCircleOutlined />}>启用</Tag>
          : <Tag color="default" icon={<CloseCircleOutlined />}>禁用</Tag>
      ),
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
            <div>{date.toLocaleDateString('zh-CN')}</div>
            <div style={{ fontSize: '12px', color: '#8c8c8c' }}>{date.toLocaleTimeString('zh-CN')}</div>
          </div>
        )
      },
    },
    {
      title: '操作',
      key: 'action',
      width: 250,
      fixed: 'right' as const,
      render: (_: any, record: LLMConfig) => (
        <Space size="small">
          <Tooltip title="测试连接">
            <Button
              type="default"
              size="small"
              icon={<ApiOutlined />}
              loading={testingId === record.id}
              onClick={() => handleTest(record.id)}
              style={{ borderRadius: 6 }}
            >
              测试
            </Button>
          </Tooltip>
          <Tooltip title="编辑配置">
            <Button
              type="default"
              size="small"
              icon={<EditOutlined />}
              onClick={() => openModal(record)}
              style={{ borderRadius: 6 }}
            >
              编辑
            </Button>
          </Tooltip>
          <Popconfirm
            title="确认删除"
            description="确定要删除这个配置吗？"
            onConfirm={() => handleDelete(record.id)}
            okText="确定"
            cancelText="取消"
            okButtonProps={{ danger: true }}
          >
            <Tooltip title="删除配置">
              <Button
                type="default"
                size="small"
                danger
                icon={<DeleteOutlined />}
                style={{ borderRadius: 6 }}
              >
                删除
              </Button>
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
            <RobotOutlined style={{ marginRight: 12, color: '#722ed1', fontSize: 22 }} />
            LLM 模型配置管理
          </div>
        }
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => openModal()}
            size="large"
            style={{ borderRadius: 8, fontWeight: 500 }}
          >
            添加配置
          </Button>
        }
      >
        <Table
          columns={columns}
          dataSource={configs}
          loading={loading}
          rowKey="id"
          pagination={{
            pageSize: 10,
            showSizeChanger: true,
            showTotal: (total) => (
              <span style={{ color: '#595959' }}>
                共 <span style={{ color: '#1890ff', fontWeight: 600 }}>{total}</span> 条配置
              </span>
            ),
            pageSizeOptions: ['10', '20', '50', '100'],
            showQuickJumper: true,
          }}
          scroll={{ x: 1000 }}
        />
      </Card>

      <Modal
        title={
          <div style={{ display: 'flex', alignItems: 'center', fontSize: 18, fontWeight: 600 }}>
            <RobotOutlined style={{ marginRight: 8, color: '#722ed1' }} />
            {editingConfig ? '编辑 LLM 配置' : '添加 LLM 配置'}
          </div>
        }
        open={modalVisible}
        onOk={handleSave}
        onCancel={closeModal}
        confirmLoading={loading}
        width={600}
        okText="保存"
        cancelText="取消"
        okButtonProps={{ style: { borderRadius: 6 } }}
        cancelButtonProps={{ style: { borderRadius: 6 } }}
      >
        <Form
          form={form}
          layout="vertical"
        >
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                label="配置名称"
                name="name"
                rules={[{ required: true, message: '请输入配置名称' }]}
              >
                <Input placeholder="如：我的DeepSeek、工作用GPT" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                label="提供商"
                name="provider"
                rules={[{ required: true, message: '请选择提供商' }]}
              >
                <Select placeholder="请选择提供商" onChange={handleProviderChange}>
                  {providers.map(p => (
                    <Option key={p.value} value={p.value}>{p.label}</Option>
                  ))}
                </Select>
              </Form.Item>
            </Col>
          </Row>

          <Form.Item
            label="API Key"
            name="api_key"
            rules={[{ required: !editingConfig, message: '请输入 API Key' }]}
            extra="从提供商控制台获取 API Key"
          >
            <Input.Password placeholder="请输入 API Key" />
          </Form.Item>

          <Form.Item
            label="API 端点"
            name="api_endpoint"
            extra="可选，留空使用默认端点"
          >
            <Input placeholder={getDefaultEndpoint()} />
          </Form.Item>

          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                label="模型名称"
                name="model_name"
                rules={[{ required: true, message: '请选择或输入模型名称' }]}
              >
                <Select placeholder="请选择模型" showSearch allowClear>
                  {getProviderModels().map(m => (
                    <Option key={m} value={m}>{m}</Option>
                  ))}
                </Select>
              </Form.Item>
            </Col>
            <Col span={6}>
              <Form.Item
                label="温度参数"
                name="temperature"
                extra="0-2，越高越随机"
              >
                <InputNumber min={0} max={2} step={0.1} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={6}>
              <Form.Item
                label="最大Token数"
                name="max_tokens"
              >
                <InputNumber min={1} max={32000} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
          </Row>

          <Form.Item
            label="启用状态"
            name="is_active"
            valuePropName="checked"
          >
            <Switch checkedChildren="启用" unCheckedChildren="禁用" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
