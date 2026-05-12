# 配置文件说明

## 配置文件位置

配置文件位于后端可执行文件所在目录，文件名为 `config.json`。

## 配置文件格式

```json
{
  "server_port": "8081",
  "proxy_enabled": true,
  "http_proxy": "http://172.16.100.100:3128",
  "https_proxy": "http://172.16.100.100:3128"
}
```

## 配置项说明

| 配置项 | 类型 | 说明 | 默认值 | 示例 |
|--------|------|------|--------|------|
| `server_port` | string | 后端服务监听端口 | `8081` | `"8081"` |
| `proxy_enabled` | bool | 是否启用代理 | `false` | `true` 或 `false` |
| `http_proxy` | string | HTTP请求使用的代理地址 | 空 | `"http://172.16.100.100:3128"` |
| `https_proxy` | string | HTTPS请求使用的代理地址 | 空 | `"http://172.16.100.100:3128"` |

## 代理配置

### 基本代理配置

如果你的服务器需要通过代理访问外部API（如 DeepSeek、智谱AI），请配置代理地址：

```json
{
  "server_port": "8081",
  "proxy_enabled": true,
  "http_proxy": "http://172.16.100.100:3128",
  "https_proxy": "http://172.16.100.100:3128"
}

### 代理认证

如果代理服务器需要认证，请在代理地址中包含用户名和密码：

```json
{
  "server_port": "8081",
  "proxy_enabled": true,
  "http_proxy": "http://username:password@172.16.100.100:3128",
  "https_proxy": "http://username:password@172.16.100.100:3128"
}
```

### 不使用代理

如果不需要代理，可以将 `proxy_enabled` 设置为 `false`：

```json
{
  "server_port": "8081",
  "proxy_enabled": false,
  "http_proxy": "",
  "https_proxy": ""
}
```

或直接删除配置文件，系统会使用默认配置。

## 配置优先级

配置的加载顺序为：

1. **默认配置**：程序内置的默认值
2. **配置文件**：`config.json` 文件中的配置（覆盖默认配置）
3. **环境变量**：环境变量中的配置（覆盖配置文件）

优先级：**环境变量 > 配置文件 > 默认配置**

### 环境变量配置

也可以通过环境变量配置，环境变量会覆盖配置文件：

```bash
# Linux/Mac
export SERVER_PORT=8081
export PROXY_ENABLED=true
export HTTP_PROXY=http://172.16.100.100:3128
export HTTPS_PROXY=http://172.16.100.100:3128

# Windows PowerShell
$env:SERVER_PORT = "8081"
$env:PROXY_ENABLED = "true"
$env:HTTP_PROXY = "http://172.16.100.100:3128"
$env:HTTPS_PROXY = "http://172.16.100.100:3128"
```

## 部署时配置

### 本地开发环境

在本地开发时，可以在 `backend` 目录下创建 `config.json` 文件：

```bash
cd d:\workspace\wowowow\backend
# 创建 config.json 文件
```

### 生产环境部署

部署到生产环境时，需要将 `config.json` 文件放在后端可执行文件所在目录：

```bash
# 后端可执行文件位置
/opt/data-sampling-tool/data-sampling-tool

# 配置文件位置（与可执行文件同目录）
/opt/data-sampling-tool/config.json
```

**部署步骤**：

1. **创建配置文件**：
   ```bash
   sudo nano /opt/data-sampling-tool/config.json
   ```

2. **添加配置内容**：
   ```json
   {
     "server_port": "8081",
     "http_proxy": "http://172.16.100.100:3128",
     "https_proxy": "http://172.16.100.100:3128"
   }
   ```

3. **重启服务**：
   ```bash
   sudo systemctl restart data-sampling-tool
   ```

4. **验证配置**：
   ```bash
   # 查看日志，确认配置加载成功
   sudo journalctl -u data-sampling-tool -f
   ```

   预期日志输出：
   ```
   从配置文件加载配置成功
   配置加载成功: 端口=8081, HTTP代理=http://172.16.100.100:3128, HTTPS代理=http://172.16.100.100:3128
   ```

## 配置示例

### 示例1：无代理配置

```json
{
  "server_port": "8081",
  "proxy_enabled": false
}
```

### 示例2：使用代理

```json
{
  "server_port": "8081",
  "proxy_enabled": true,
  "http_proxy": "http://172.16.100.100:3128",
  "https_proxy": "http://172.16.100.100:3128"
}

### 示例3：代理需要认证

```json
{
  "server_port": "8081",
  "proxy_enabled": true,
  "http_proxy": "http://admin:password123@172.16.100.100:3128",
  "https_proxy": "http://admin:password123@172.16.100.100:3128"
}

### 示例4：不同端口

```json
{
  "server_port": "9090",
  "proxy_enabled": true,
  "http_proxy": "http://172.16.100.100:3128",
  "https_proxy": "http://172.16.100.100:3128"
}

## 故障排查

### 问题1：配置文件未生效

**症状**：日志显示"配置文件不存在，使用默认配置"

**解决方案**：
1. 确认配置文件位置正确（与可执行文件同目录）
2. 确认文件名为 `config.json`（小写）
3. 确认文件格式正确（JSON格式）

### 问题2：代理配置未生效

**症状**：日志显示代理配置为空

**解决方案**：
1. 检查配置文件中代理配置项是否正确
2. 检查 JSON 格式是否正确（注意引号、逗号）
3. 查看日志确认配置是否加载

### 问题3：代理连接失败

**症状**：日志显示代理连接错误

**解决方案**：
1. 确认代理地址是否正确
2. 确认代理服务器是否可用
3. 确认代理是否需要认证
4. 在服务器上测试代理：
   ```bash
   curl -x http://172.16.100.100:3128 https://api.deepseek.com
   ```

## 注意事项

1. **JSON 格式**：配置文件必须是有效的 JSON 格式
2. **文件编码**：建议使用 UTF-8 编码
3. **权限**：确保程序有读取配置文件的权限
4. **重启**：修改配置文件后需要重启服务才能生效
5. **安全性**：不要将包含敏感信息的配置文件提交到代码仓库

## 配置文件模板

可以将以下模板复制到 `config.json` 文件中：

```json
{
  "server_port": "8081",
  "proxy_enabled": false,
  "http_proxy": "http://your-proxy-host:port",
  "https_proxy": "http://your-proxy-host:port"
}
```

根据实际情况修改配置项即可。

## 代理开关说明

`proxy_enabled` 配置项用于控制是否启用代理：

- **`true`**：启用代理，所有外部 API 请求都会通过配置的代理服务器
- **`false`**：禁用代理，所有外部 API 请求都会直接访问（默认值）

**使用场景**：

1. **生产环境**：如果服务器在内网，需要通过代理访问外部 API，设置为 `true`
2. **本地开发**：如果可以直接访问外部 API，设置为 `false`
3. **测试代理**：可以快速切换 `true/false` 来测试代理是否正常工作
