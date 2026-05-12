import { BrowserRouter, Routes, Route, Link } from 'react-router-dom'
import { Layout, Menu, ConfigProvider } from 'antd'
import { HomeOutlined, DatabaseOutlined, TableOutlined, ExperimentOutlined, RobotOutlined } from '@ant-design/icons'
import DataSourceManagement from './pages/DataSourceManagement'
import TableStructureManagement from './pages/TableStructureManagement'
import SamplingTaskManagement from './pages/SamplingTaskManagement'
import LLMConfigManagement from './pages/LLMConfigManagement'
import { ThemeProvider, useTheme } from './contexts/ThemeContext'

const { Header, Content, Sider } = Layout

function AppContent() {
  const { theme } = useTheme()

  const menuItems = [
    {
      key: '1',
      icon: <HomeOutlined />,
      label: <Link to="/">首页</Link>,
    },
    {
      key: '2',
      icon: <DatabaseOutlined />,
      label: <Link to="/data-sources">数据源管理</Link>,
    },
    {
      key: '3',
      icon: <TableOutlined />,
      label: <Link to="/table-structure">表结构管理</Link>,
    },
    {
      key: '4',
      icon: <RobotOutlined />,
      label: <Link to="/llm-config">LLM配置</Link>,
    },
    {
      key: '5',
      icon: <ExperimentOutlined />,
      label: <Link to="/sampling">抽样任务</Link>,
    },
  ]

  return (
    <ConfigProvider theme={theme}>
      <BrowserRouter>
        <Layout style={{ minHeight: '100vh' }}>
          <Sider
            width={240}
            style={{
              background: 'linear-gradient(180deg, #ffffff 0%, #fafafa 100%)',
              overflow: 'auto',
              height: '100vh',
              position: 'fixed',
              left: 0,
              top: 0,
              bottom: 0,
            }}
          >
            <div style={{
              height: 64,
              margin: '16px 16px 24px',
              background: 'linear-gradient(135deg, #1890ff 0%, #096dd9 100%)',
              borderRadius: '12px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: '#ffffff',
              fontSize: '18px',
              fontWeight: 'bold',
              boxShadow: '0 4px 12px rgba(24, 144, 255, 0.3)',
            }}>
              <DatabaseOutlined style={{ marginRight: '8px', fontSize: '24px' }} />
              数据抽样工具
            </div>
            <Menu
              mode="inline"
              defaultSelectedKeys={['1']}
              items={menuItems}
              style={{ borderRight: 'none' }}
            />
          </Sider>
          <Layout style={{ marginLeft: 240 }}>
            <Header style={{
              background: 'linear-gradient(90deg, #ffffff 0%, #fafafa 100%)',
              padding: '0 32px',
              borderBottom: '1px solid #f0f0f0',
              display: 'flex',
              alignItems: 'center',
              boxShadow: '0 2px 8px rgba(0, 0, 0, 0.06)',
            }}>
              <div style={{
                fontSize: '20px',
                fontWeight: 600,
                color: '#262626',
                display: 'flex',
                alignItems: 'center',
              }}>
                <ExperimentOutlined style={{ marginRight: '12px', color: '#1890ff', fontSize: '24px' }} />
                企业数据抽样工具
              </div>
            </Header>
            <Content style={{
              margin: '24px 24px 0',
              overflow: 'auto',
              background: '#f0f2f5',
            }}>
              <div style={{
                padding: 24,
                background: '#ffffff',
                minHeight: 'calc(100vh - 112px)',
                borderRadius: '12px',
                boxShadow: '0 2px 8px rgba(0, 0, 0, 0.06)',
              }}>
                <Routes>
                  <Route path="/" element={<div style={{ textAlign: 'center', padding: '60px 20px' }}>
                    <div style={{ fontSize: '48px', marginBottom: '24px', color: '#1890ff' }}>
                      🎯
                    </div>
                    <h1 style={{ fontSize: '32px', marginBottom: '16px', color: '#262626' }}>
                      欢迎使用企业数据抽样工具
                    </h1>
                    <p style={{ fontSize: '16px', color: '#595959', marginBottom: '32px' }}>
                      高效、便捷的企业级数据抽样解决方案
                    </p>
                    <div style={{ display: 'flex', justifyContent: 'center', gap: '16px', flexWrap: 'wrap' }}>
                      <div style={{
                        padding: '24px',
                        background: '#f5f5f5',
                        borderRadius: '8px',
                        minWidth: '200px',
                        textAlign: 'center',
                      }}>
                        <DatabaseOutlined style={{ fontSize: '32px', color: '#1890ff', marginBottom: '12px' }} />
                        <h3 style={{ marginBottom: '8px' }}>数据源管理</h3>
                        <p style={{ fontSize: '14px', color: '#8c8c8c' }}>配置和管理数据库连接</p>
                      </div>
                      <div style={{
                        padding: '24px',
                        background: '#f5f5f5',
                        borderRadius: '8px',
                        minWidth: '200px',
                        textAlign: 'center',
                      }}>
                        <TableOutlined style={{ fontSize: '32px', color: '#52c41a', marginBottom: '12px' }} />
                        <h3 style={{ marginBottom: '8px' }}>表结构管理</h3>
                        <p style={{ fontSize: '14px', color: '#8c8c8c' }}>查看和管理表结构</p>
                      </div>
                      <div style={{
                        padding: '24px',
                        background: '#f5f5f5',
                        borderRadius: '8px',
                        minWidth: '200px',
                        textAlign: 'center',
                      }}>
                        <RobotOutlined style={{ fontSize: '32px', color: '#722ed1', marginBottom: '12px' }} />
                        <h3 style={{ marginBottom: '8px' }}>LLM配置</h3>
                        <p style={{ fontSize: '14px', color: '#8c8c8c' }}>配置大模型API</p>
                      </div>
                      <div style={{
                        padding: '24px',
                        background: '#f5f5f5',
                        borderRadius: '8px',
                        minWidth: '200px',
                        textAlign: 'center',
                      }}>
                        <ExperimentOutlined style={{ fontSize: '32px', color: '#fa8c16', marginBottom: '12px' }} />
                        <h3 style={{ marginBottom: '8px' }}>抽样任务</h3>
                        <p style={{ fontSize: '14px', color: '#8c8c8c' }}>创建和执行抽样任务</p>
                      </div>
                    </div>
                  </div>} />
                  <Route path="/data-sources" element={<DataSourceManagement />} />
                  <Route path="/table-structure" element={<TableStructureManagement />} />
                  <Route path="/llm-config" element={<LLMConfigManagement />} />
                  <Route path="/sampling" element={<SamplingTaskManagement />} />
                </Routes>
              </div>
            </Content>
          </Layout>
        </Layout>
      </BrowserRouter>
    </ConfigProvider>
  )
}

function App() {
  return (
    <ThemeProvider>
      <AppContent />
    </ThemeProvider>
  )
}

export default App
