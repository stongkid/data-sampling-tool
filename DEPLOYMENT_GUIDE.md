# 前端部署与配置指南

## 问题说明

当你通过 `nohup python -m SimpleHTTPServer 3000` 启动前端时，前端无法连接到后端，这是因为：

1. **前端 API 地址配置错误**：前端代码中配置的 API 地址是 `http://localhost:8081/api/v1`
2. **浏览器解析 localhost**：当你在浏览器中访问 `http://服务器IP:3000` 时，前端会尝试连接到**浏览器所在机器**的 `localhost:8081`，而不是服务器的后端

## 解决方案

### 1. 修改前端 API 配置

我已经创建了一个统一的 API 配置文件：`frontend/src/api/config.ts`

**修改步骤**：

1. 打开文件：`frontend/src/api/config.ts`
2. 将 `API_BASE_URL` 修改为你的服务器实际 IP 地址：

```typescript
// 修改前
export const API_BASE_URL = 'http://localhost:8081/api/v1'

// 修改后（示例）
export const API_BASE_URL = 'http://192.168.1.100:8081/api/v1'
```

3. 重新构建前端：

```bash
cd frontend
npm run build
```

4. 重新部署前端文件到服务器

### 2. 部署方式对比

#### 方式1：使用 Python SimpleHTTPServer（当前方式）

```bash
# 在服务器上启动前端
cd /path/to/frontend/dist
nohup python -m SimpleHTTPServer 3000 > ../logs/frontend.log 2>&1 &
```

**访问地址**：`http://服务器IP:3000`

**优点**：
- 简单快速
- 无需额外配置

**缺点**：
- 性能较差
- 不支持 HTTPS
- 不适合生产环境

#### 方式2：使用 Nginx（推荐生产环境）

```nginx
server {
    listen 80;
    server_name your-server-ip;

    # 前端静态文件
    location / {
        root /var/www/data-sampling-tool;
        try_files $uri $uri/ /index.html;
        index index.html;
    }

    # 后端API代理
    location /api/ {
        proxy_pass http://localhost:8081;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # 超时设置
        proxy_connect_timeout 150s;
        proxy_send_timeout 150s;
        proxy_read_timeout 150s;
    }
}
```

**访问地址**：`http://服务器IP`

**优点**：
- 性能更好
- 支持 HTTPS
- 支持反向代理
- 适合生产环境

### 3. SQLite 数据库说明

**不需要手动创建数据库！**

后端会自动创建 `data-sampling-tool.db` 数据库文件，该数据库用于存储：

- 数据源配置（DataSource）
- 表映射配置（TableMapping）
- 字段映射配置（FieldMapping）
- 采样任务配置（SamplingTask）
- LLM 配置（LLMConfig）

**数据库位置**：
- 默认位置：后端可执行文件所在目录
- 例如：`/opt/data-sampling-tool/data-sampling-tool.db`

**数据库初始化**：
- 后端启动时会自动初始化
- 如果数据库文件不存在，会自动创建
- 如果表结构有变化，会自动迁移

### 4. 完整部署流程

#### 步骤1：修改前端 API 配置

```bash
# 在本地开发机器上
cd d:\workspace\wowowow\frontend\src\api

# 编辑 config.ts 文件
# 将 API_BASE_URL 修改为服务器 IP 地址
```

#### 步骤2：重新构建前端

```bash
cd d:\workspace\wowowow\frontend
npm run build
```

#### 步骤3：上传前端文件到服务器

```bash
# 使用 SCP 上传
scp -r d:\workspace\wowowow\frontend\dist/* user@server:/var/www/data-sampling-tool/
```

#### 步骤4：启动前端服务

**方式1：Python SimpleHTTPServer**

```bash
cd /var/www/data-sampling-tool
nohup python -m SimpleHTTPServer 3000 > /var/log/data-sampling-tool/frontend.log 2>&1 &
```

**方式2：Nginx**

```bash
# 确保 Nginx 已安装并配置
sudo systemctl restart nginx
```

#### 步骤5：启动后端服务

```bash
# 使用 systemd 启动
sudo systemctl start data-sampling-tool

# 或直接运行
cd /opt/data-sampling-tool
nohup ./data-sampling-tool > /var/log/data-sampling-tool/backend.log 2>&1 &
```

#### 步骤6：验证部署

```bash
# 检查后端服务
curl http://localhost:8081/api/v1/health

# 检查前端服务
curl http://localhost:3000

# 或在浏览器中访问
# http://服务器IP:3000
```

### 5. 故障排查

#### 问题1：前端无法连接到后端

**症状**：浏览器控制台显示网络错误

**排查步骤**：

1. 检查查前端 API 配置：
   ```bash
   # 查看构建后的文件
   grep -r "localhost:8081" /var/www/data-sampling-tool/
   ```

2. 检查后端服务是否运行：
   ```bash
   sudo systemctl status data-sampling-tool
   # 或
   ps aux | grep data-sampling-tool
   ```

3. 检查后端端口是否监听：
   ```bash
   netstat -tlnp | grep 8081
   ```

4. 检查防火墙：
   ```bash
   sudo ufw status
   sudo ufw allow 8081
   ```

#### 问题2：数据库连接失败

**症状**：保存数据源时提示连接失败

**排查步骤**：

1. 检查 SQLite 数据库文件：
   ```bash
   ls -lh /opt/data-sampling-tool/data-sampling-tool.db
   ```

2. 检查数据库权限：
   ```bash
   ls -l /opt/data-sampling-tool/data-sampling-tool.db
   ```

3. 查看后端日志：
   ```bash
   sudo journalctl -u data-sampling-tool -f
   ```

#### 问题3：跨域问题

**症状**：浏览器控制台显示 CORS 错误

**解决方案**：

后端已经配置了 CORS，允许所有来源：

```go
r.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"*"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
    ExposeHeaders:    []string{"Content-Length"},
    AllowCredentials: true,
}))
```

如果仍有问题，检查后端日志。

### 6. 快速修复命令

如果你现在就想快速修复，可以执行以下命令：

```bash
# 1. 修改前端 API 配置
cd d:\workspace\wowowow\frontend\src\api
# 编辑 config.ts，将 localhost 改为服务器 IP

# 2. 重新构建前端
cd d:\workspace\wowowow\frontend
npm run build

# 3. 上传到服务器（替换为你的服务器信息）
scp -r dist/* user@your-server-ip:/var/www/data-sampling-tool/

# 4. 在服务器上重启前端服务
ssh user@your-server-ip
cd /var/www/data-sampling-tool
pkill -f "SimpleHTTPServer"
nohup python -m SimpleHTTPServer 3000 > /var/log/data-sampling-tool/frontend.log 2>&1 &
```

## 总结

1. **必须修改前端 API 配置**：将 `localhost` 改为服务器实际 IP
2. **SQLite 数据库自动创建**：无需手动创建
3. **推荐使用 Nginx**：生产环境建议使用 Nginx 而不是 SimpleHTTPServer
4. **检查防火墙**：确保 8081 端口可访问

修改完成后，重新构建并部署前端即可解决问题。
