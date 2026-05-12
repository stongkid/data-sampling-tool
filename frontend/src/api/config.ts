// API 配置文件
// 部署时请将 API_BASE_URL 修改为实际的服务器地址
// 例如：const API_BASE_URL = 'http://192.168.1.100:8081/api/v1'

// export const API_BASE_URL = 'http://172.16.204.209:8081/api/v1'
export const API_BASE_URL = 'http://localhost:8081/api/v1'

// 如果需要支持多个环境，可以使用以下方式：
// const getApiBaseUrl = () => {
//   const env = import.meta.env.MODE || 'development'
//   switch (env) {
//     case 'production':
//       return 'http://your-server-ip:8081/api/v1'
//     default:
//       return 'http://localhost:8081/api/v1'
//   }
// }
// export const API_BASE_URL = getApiBaseUrl()
