import { useState, useEffect } from 'react'
import { Table, Button, Modal, Form, Input, Select, message, Space, Popconfirm, Card, Tag, Tooltip, Switch } from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined, DatabaseOutlined, ThunderboltOutlined } from '@ant-design/icons'
import { dataSourceApi } from '../api/dataSource'
import type { DataSource } from '../types'

const { Option } = Select

export default function DataSourceManagement() {
  const [dataSources, setDataSources] = useState<DataSource[]>([])
  const [loading, setLoading] = useState(false)
  const [modalVisible, setModalVisible] = useState(false)
  const [editingDataSource, setEditingDataSource] = useState<DataSource | null>(null)
  const [form] = Form.useForm()
  const [testingId, setTestingId] = useState<number | null>(null)

  // 加载数据源列表
  const loadDataSources = async () => {
    setLoading(true)
    try {
      const response = await dataSourceApi.getList()
      if (response.code === 200) {
        setDataSources(response.data)
      } else {
        message.error(response.message || '加载数据源失败')
      }
    } catch (error) {
      message.error('加载数据源失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadDataSources()
  }, [])

  // 打开新增/编辑模态框
  const openModal = (dataSource?: DataSource) => {
    if (dataSource) {
      setEditingDataSource(dataSource)
      form.setFieldsValue(dataSource)
    } else {
      setEditingDataSource(null)
      form.resetFields()
    }
    setModalVisible(true)
  }

  // 关闭模态框
  const closeModal = () => {
    setModalVisible(false)
    setEditingDataSource(null)
    form.resetFields()
  }

  // 保存数据源
  const handleSave = async () => {
    try {
      const values = await form.validateFields()
      setLoading(true)
      
      if (editingDataSource) {
        // 更新
        await dataSourceApi.update(editingDataSource.id, values)
        message.success('更新成功')
      } else {
        // 新增
        await dataSourceApi.create(values)
        message.success('创建成功')
      }
      
      closeModal()
      loadDataSources()
    } catch (error) {
      message.error('保存失败')
    } finally {
      setLoading(false)
    }
  }

  // 删除数据源
  const handleDelete = async (id: number) => {
    try {
      await dataSourceApi.delete(id)
      message.success('删除成功')
      loadDataSources()
    } catch (error) {
      message.error('删除失败')
    }
  }

  // 测试连接
  const handleTestConnection = async (id: number) => {
    setTestingId(id)
    try {
      const response = await dataSourceApi.testConnection(id)
      if (response.code === 200) {
        if (response.data.success) {
          message.success('连接测试成功')
        } else {
          message.error(response.data.message || '连接测试失败')
        }
      } else {
        message.error(response.message || '连接测试失败')
      }
    } catch (error) {
      message.error('连接测试失败')
    } finally {
      setTestingId(null)
    }
  }

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
      render: (id: number) => (
        <Tag color="blue" style={{ fontWeight: 500, padding: '2px 8px', lineHeight: '20px' }}>
          #{id}
        </Tag>
      ),
    },
    {
      title: '数据源名称',
      dataIndex: 'name',
      key: 'name',
      width: 200,
      render: (name: string) => (
        <div style={{ display: 'flex', alignItems: 'center', lineHeight: '24px', padding: '0 12px' }}>
          <DatabaseOutlined style={{ marginRight: 8, color: '#1890ff', fontSize: 16, flexShrink: 0 }} />
          <span style={{ fontWeight: 500, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', maxWidth: '140px' }}>{name}</span>
        </div>
      ),
    },
    {
      title: '数据库类型',
      dataIndex: 'db_type',
      key: 'db_type',
      width: 140,
      render: (type: string) => {
        const colorMap: Record<string, string> = {
          mysql: 'blue',
          postgresql: 'green',
        }
        return (
          <Tag color={colorMap[type] || 'default'} style={{ fontWeight: 500, padding: '2px 8px', lineHeight: '20px', display: 'inline-block' }}>
            {type?.toUpperCase() || '-'}
          </Tag>
        )
      },
    },
    {
      title: '连接信息',
      key: 'connection',
      width: 280,
      render: (_: any, record: DataSource) => (
        <div style={{ fontSize: '13px', color: '#595959', lineHeight: '24px' }}>
          <div style={{ marginBottom: 4 }}>
            <span style={{ color: '#8c8c8c', marginRight: 8 }}>主机:</span>
            {record.host}
          </div>
          <div>
            <span style={{ color: '#8c8c8c', marginRight: 8 }}>端口:</span>
            {record.port}
          </div>
        </div>
      ),
    },
    {
      title: '数据库',
      dataIndex: 'database',
      key: 'database',
      width: 150,
      render: (database: string) => (
        <Tooltip title={database}>
          <Tag color="purple" style={{ maxWidth: 120, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', padding: '2px 8px', lineHeight: '20px' }}>
            {database}
          </Tag>
        </Tooltip>
      ),
    },
    {
      title: '用户名',
      dataIndex: 'username',
      key: 'username',
      width: 120,
      render: (username: string) => (
        <span style={{ color: '#595959', lineHeight: '24px' }}>{username}</span>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (text: string) => {
        if (!text) return '-'
        try {
          const date = new Date(text)
          return (
            <div style={{ fontSize: '13px', color: '#595959', lineHeight: '24px' }}>
              <div style={{ fontWeight: 500 }}>{date.toLocaleDateString('zh-CN')}</div>
              <div style={{ fontSize: '12px', color: '#8c8c8c' }}>{date.toLocaleTimeString('zh-CN')}</div>
            </div>
          )
        } catch (error) {
          return text
        }
      },
    },
    {
      title: '操作',
      key: 'action',
      width: 280,
      fixed: 'right' as const,
      render: (_: any, record: DataSource) => (
        <Space size="small">
          <Tooltip title="测试数据库连接">
            <Button
              type="primary"
              size="small"
              icon={<ThunderboltOutlined />}
              loading={testingId === record.id}
              onClick={() => handleTestConnection(record.id)}
              style={{ borderRadius: 6 }}
            >
              测试连接
            </Button>
          </Tooltip>
          <Tooltip title="编辑数据源配置">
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
            description="确定要删除这个数据源吗？此操作不可恢复。"
            onConfirm={() => handleDelete(record.id)}
            okText="确定"
            cancelText="取消"
            okButtonProps={{ danger: true }}
          >
            <Tooltip title="删除数据源">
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
            <DatabaseOutlined style={{ marginRight: 12, color: '#1890ff', fontSize: 22 }} />
            数据源管理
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
            新增数据源
          </Button>
        }
      >
        <Table
          columns={columns}
          dataSource={dataSources}
          loading={loading}
          rowKey="id"
          pagination={{
            pageSize: 10,
            showSizeChanger: true,
            showTotal: (total) => (
              <span style={{ color: '#595959' }}>
                共 <span style={{ color: '#1890ff', fontWeight: 600 }}>{total}</span> 条数据
              </span>
            ),
            pageSizeOptions: ['10', '20', '50', '100'],
            showQuickJumper: true,
          }}
          scroll={{ x: 1200 }}
        />
      </Card>

      <Modal
        title={
          <div style={{ display: 'flex', alignItems: 'center', fontSize: 18, fontWeight: 600 }}>
            {editingDataSource ? <EditOutlined style={{ marginRight: 8, color: '#1890ff' }} /> : <PlusOutlined style={{ marginRight: 8, color: '#52c41a' }} />}
            {editingDataSource ? '编辑数据源' : '新增数据源'}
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
          initialValues={{
            db_type: 'mysql',
            port: 3306,
          }}
        >
          <Form.Item
            label="数据源名称"
            name="name"
            rules={[{ required: true, message: '请输入数据源名称' }]}
          >
            <Input 
              placeholder="请输入数据源名称" 
              prefix={<DatabaseOutlined style={{ color: '#8c8c8c' }} />}
              size="large"
            />
          </Form.Item>

          <Form.Item
            label="数据库类型"
            name="db_type"
            rules={[{ required: true, message: '请选择数据库类型' }]}
          >
            <Select placeholder="请选择数据库类型" size="large">
              <Option value="mysql">
                <span style={{ color: '#1890ff' }}>MySQL</span>
              </Option>
              <Option value="postgresql">
                <span style={{ color: '#52c41a' }}>PostgreSQL</span>
              </Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="主机地址"
            name="host"
            rules={[{ required: true, message: '请输入主机地址' }]}
          >
            <Input placeholder="例如: localhost" size="large" />
          </Form.Item>

          <Form.Item
            label="端口"
            name="port"
            rules={[{ required: true, message: '请输入端口' }]}
          >
            <Input type="number" placeholder="例如: 3306" size="large" />
          </Form.Item>

          <Form.Item
            label="数据库名称"
            name="database"
            rules={[{ required: true, message: '请输入数据库名称' }]}
          >
            <Input placeholder="请输入数据库名称" size="large" />
          </Form.Item>

          <Form.Item
            label="用户名"
            name="username"
            rules={[{ required: true, message: '请输入用户名' }]}
          >
            <Input placeholder="请输入用户名" size="large" />
          </Form.Item>

          <Form.Item
            label="密码"
            name="password"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password placeholder="请输入密码" size="large" />
          </Form.Item>

          <Form.Item 
            label="码表数据源" 
            name="is_code_source" 
            valuePropName="checked"
            tooltip="标记此数据源为码表数据源，用于智能解析时查询code值"
          >
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}