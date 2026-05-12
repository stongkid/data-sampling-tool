# 数据采样工具 - 生产环境一键部署文档

## 📋 部署前准备清单

### 1.1 需要提前准备的内容

- [ ] 服务器IP地址或域名
- [ ] 服务器SSH访问权限
- [ ] LLM API Key（DeepSeek或智谱AI）
- [ ] 服务器root权限或sudo权限

### 1.2 本地开发环境要求

| 软件      | 版本要求    | 检查命令            |
| ------- | ------- | --------------- |
| Go      | 1.24.0+ | `go version`    |
| Node.js | 18.x+   | `node -v`       |
| npm     | 9.x+    | `npm -v`        |
| Git     | 任意版本    | `git --version` |

### 1.3 服务器环境要求

| 软件      | 版本要求    | 安装命令                     |
| ------- | ------- | ------------------------ |
| Go      | 1.24.0+ | 见下方安装步骤                  |
| Node.js | 18.x+   | 见下方安装步骤                  |
| Nginx   | 任意版本    | `sudo apt install nginx` |

***

## 📦 第一部分：本地打包（在开发机器上执行）

### 步骤1：打包后端

#### 1.1 进入后端目录

```bash
cd d:\workspace\wowowow\backend
```

#### 1.2 编译为Linux可执行文件

```bash
# 方式1：交叉编译（推荐，适用于Linux服务器）
set GOOS=linux
set GOARCH=amd64
go build -ldflags "-s -w" -o data-sampling-tool

# 方式2：Windows本地编译（适用于Windows服务器）
go build -ldflags "-s -w" -o data-sampling-tool.exe
```

**说明**：

- `-ldflags "-s -w"`：减小可执行文件大小
- 编译成功后会生成 `data-sampling-tool` 文件

#### 1.3 验证编译结果

```bash
# Linux
ls -lh data-sampling-tool

# Windows
dir data-sampling-tool.exe
```

预期输出：

```
-rwxr-xr-x 1 user user 15M data-sampling-tool
```

### 步骤2：打包前端

#### 2.1 进入前端目录

```bash
cd d:\workspace\wowowow\frontend
```

#### 2.2 安装依赖（首次打包需要）

```bash
npm install
```

#### 2.3 修改API地址（重要！）

编辑 `frontend/src/api/llm.ts`：

```typescript
// 找到这一行
const API_BASE_URL = 'http://localhost:8081/api/v1'

// 修改为生产服务器地址（示例）
const API_BASE_URL = 'http://192.168.1.100:8081/api/v1'
// 或使用域名
// const API_BASE_URL = 'https://your-domain.com/api/v1'
```

**同时修改其他API文件**（如果有）：

- `frontend/src/api/datasource.ts`
- `frontend/src/api/sampling.ts`
- `frontend/src/api/table-mapping.ts`

#### 2.4 生产构建

```bash
npm run build
```

**说明**：

- 构建产物在 `frontend/dist/` 目录
- 构建时间约1-3分钟

#### 2.5 验证构建结果

```bash
# 检查dist目录
ls -lh dist/
```

预期输出：

```
total 1.2M
-rw-r--r-- 1 user user 500K index.html
-rw-r--r-- 1 user user 700K assets/
```

### 步骤3：创建部署包

#### 3.1 创建部署目录

```bash
# 在项目根目录创建
mkdir d:\workspace\wowowow\deploy
```

#### 3.2 复制文件到部署目录

```bash
# 复制后端可执行文件
copy d:\workspace\wowowow\backend\data-sampling-tool d:\workspace\wowowow\deploy\

# 复制前端构建产物
xcopy d:\workspace\wowowow\frontend\dist d:\workspace\wowowow\deploy\frontend /E /I /Y

# 复制配置文件（可选）
copy d:\workspace\wowowow\nginx.conf d:\workspace\wowowow\deploy\
copy d:\workspace\wowowow\deploy.sh d:\workspace\wowowow\deploy\
```

#### 3.3 打包为zip

```bash
# Windows使用PowerShell
Compress-Archive -Path d:\workspace\wowowow\deploy -DestinationPath d:\workspace\wowowow\data-sampling-tool-deploy.zip
```

**部署包结构**：

```
data-sampling-tool-deploy.zip
├── data-sampling-tool          # 后端可执行文件
├── frontend/                   # 前端静态文件
│   ├── index.html
│   └── assets/
├── nginx.conf                 # Nginx配置文件
└── deploy.sh                  # 一键部署脚本
```

***

## 🚀 第二部分：服务器环境准备（在服务器上执行）

### 步骤4：连接服务器

```bash
# 使用SSH连接
ssh root@your-server-ip



# 或使用密钥
ssh -i ~/.ssh/your-key.pem root@your-server-ip
```

### 步骤5：安装Go环境

#### 5.1 下载Go安装包

```bash
# 创建临时目录
cd /tmp

# 下载Go 1.24.0（64位Linux）
wget https://go.dev/dl/go1.24.0.linux-amd64.tar.gz

# 或使用国内镜像（更快）
wget https://mirrors.aliyun.com/golang/go1.24.0.linux-amd64.tar.gz
```

#### 5.2 解压并安装

```bash
# 删除旧版本（如果有）
sudo rm -rf /usr/local/go

# 解压到/usr/local
sudo tar -C /usr/local -xzf go1.24.0.linux-amd64.tar.gz
```

#### 5.3 配置环境变量

```bash
# 编辑环境变量文件
sudo nano /etc/profile

# 添加以下内容到文件末尾
export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go
```

保存并退出（Ctrl+X，Y，Enter）

#### 5.4 使环境变量生效

```bash
source /etc/profile

# 验证安装
go version
```

预期输出：

```
go version go1.24.0 linux/amd64
```

### 步骤6：安装Node.js环境

（重要说明：必须使用 Node.js 18.x 或更高版本，因为 React 18.2.0 硬性要求 Node.js >= 18.0.0）

#### 6.1 使用NodeSource安装（推荐）

```bash
# 下载NodeSource安装脚本
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -

# 验证安装
node -v
npm -v
```

预期输出：

```
v18.x.x
9.x.x
```

#### 6.2 或使用包管理器安装

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install -y nodejs npm

# CentOS/RHEL
sudo yum install -y nodejs npm
```

**Node.js 16.x vs 18.x 的区别**：

| 特性       | Node.js 16.x | Node.js 18.x | 对当前工具的影响            |
| -------- | ------------ | ------------ | ------------------- |
| LTS支持期   | 2024-04-30   | 2025-04-01   | 18.x 支持更久           |
| 性能       | 良好           | 更优           | 18.x 性能更好           |
| ES特性支持   | ES2021       | ES2022+      | 支持更多JS特性            |
| 内置API    | Fetch API    | 更现代的API      | 更好的API支持            |
| 内存管理     | V8引擎优化       | 更好的GC        | 更稳定的内存管理            |
| React兼容性 | ❌ 不兼容        | ✅ 完全兼容       | React 18.2.0要求18.x+ |
| Vite兼容性  | ⚠️ 可用但不推荐    | ✅ 推荐配置       | Vite在18.x上性能更好      |

**为什么必须使用18.x？**

1. **React 18.2.0 硬性要求**
   - React 18.2.0 明确要求 Node.js >= 18.0.0
   - 使用 Node.js 16.x 会导致构建失败
2. **更好的性能和稳定性**
   - Node.js 18.x 有更好的V8引擎优化
   - 更长的LTS支持期（到2025年4月）
3. **Vite推荐配置**
   - Vite 5.x 在 Node.js 18.x 上性能更好
   - 官方推荐使用 Node.js 18.x

### 步骤7：安装Nginx

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install -y nginx

# 启动Nginx
sudo systemctl start nginx
sudo systemctl enable nginx

# 验证
sudo systemctl status nginx
```

### 步骤8：创建部署目录

```bash
# 创建应用目录
sudo mkdir -p /opt/data-sampling-tool
sudo mkdir -p /var/www/data-sampling-tool

# 创建日志目录
sudo mkdir -p /var/log/data-sampling-tool

# 设置权限
sudo chown -R $USER:$USER /opt/data-sampling-tool
sudo chown -R $USER:$USER /var/www/data-sampling-tool
```

***

## 📤 第三部分：上传部署包

### 步骤9：上传部署包

#### 9.1 使用SCP上传（Linux/Mac）

```bash
# 在本地执行
scp d:\workspace\wowowow\data-sampling-tool-deploy.zip root@your-server-ip:/tmp/
```

#### 9.2 使用SFTP上传（Windows）

使用WinSCP、FileZilla等工具：

- 连接到服务器
- 上传 `data-sampling-tool-deploy.zip` 到 `/tmp/`

#### 9.3 使用rz/sz上传（SSH工具）

```bash
# 在服务器上安装lrzsz
sudo apt install -y lrzsz

# 在本地使用sz上传
sz data-sampling-tool-deploy.zip

# 在服务器上接收
cd /tmp
rz
```

***

## ⚡ 第四部分：一键部署（在服务器上执行）

### 步骤10：解压部署包

```bash
# 进入临时目录
cd /tmp

# 解压
unzip data-sampling-tool-deploy.zip -d /tmp/deploy

# 进入解压目录
cd /tmp/deploy
```

### 步骤11：执行一键部署脚本

#### 11.1 查看部署脚本

```bash
# 查看脚本内容
cat deploy.sh
```

#### 11.2 执行部署

```bash
# 赋予执行权限
chmod +x deploy.sh

# 执行部署（会提示输入配置信息）
sudo ./deploy.sh
```

**部署脚本会自动完成**：

1. 停止旧服务
2. 备份旧版本
3. 部署新文件
4. 配置Nginx
5. 启动服务
6. 显示访问地址

***

## 📝 部署脚本内容（deploy.sh）

将以下内容保存为 `deploy.sh`：

```bash
#!/bin/bash

echo "========================================"
echo "  数据采样工具 - 一键部署脚本"
echo "========================================"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查是否为root用户
if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}错误：请使用root用户或sudo执行此脚本${NC}"
    exit 1
fi

# 获取配置信息
echo -e "${YELLOW}请输入配置信息：${NC}"
read -p "后端服务端口 [8081]: " SERVER_PORT
SERVER_PORT=${SERVER_PORT:-8081}

read -p "服务器IP或域名 [localhost]: " SERVER_DOMAIN
SERVER_DOMAIN=${SERVER_DOMAIN:-localhost}

read -p "是否启用HTTPS? (y/n) [n]: " ENABLE_HTTPS
ENABLE_HTTPS=${ENABLE_HTTPS:-n}

# 确认配置
echo ""
echo "========================================"
echo "配置信息："
echo "  后端端口: $SERVER_PORT"
echo "  服务器地址: $SERVER_DOMAIN"
echo "  启用HTTPS: $ENABLE_HTTPS"
echo "========================================"
read -p "确认部署? (y/n): " CONFIRM
if [ "$CONFIRM" != "y" ]; then
    echo "部署已取消"
    exit 0
fi

echo ""
echo -e "${GREEN}开始部署...${NC}"

# 1. 停止旧服务
echo -e "${YELLOW}[1/6] 停止旧服务...${NC}"
if systemctl is-active --quiet data-sampling-tool; then
    systemctl stop data-sampling-tool
    echo "  旧服务已停止"
else
    echo "  无运行中的服务"
fi

# 2. 备份旧版本
echo -e "${YELLOW}[2/6] 备份旧版本...${NC}"
BACKUP_DIR="/opt/backups/data-sampling-tool"
mkdir -p $BACKUP_DIR

if [ -f "/opt/data-sampling-tool/data-sampling-tool" ]; then
    BACKUP_FILE="$BACKUP_DIR/data-sampling-tool-$(date +%Y%m%d_%H%M%S)"
    cp /opt/data-sampling-tool/data-sampling-tool $BACKUP_FILE
    echo "  已备份到: $BACKUP_FILE"
    
    # 保留最近5个备份
    ls -t $BACKUP_DIR/data-sampling-tool-* | tail -n +6 | xargs -r rm -f
fi

# 3. 部署后端
echo -e "${YELLOW}[3/6] 部署后端...${NC}"
cp data-sampling-tool /opt/data-sampling-tool/
chmod +x /opt/data-sampling-tool/data-sampling-tool
echo "  后端已部署"

# 4. 部署前端
echo -e "${YELLOW}[4/6] 部署前端...${NC}"
rm -rf /var/www/data-sampling-tool/*
cp -r frontend/* /var/www/data-sampling-tool/
echo "  前端已部署"

# 5. 配置环境变量
echo -e "${YELLOW}[5/6] 配置环境变量...${NC}"
cat > /etc/systemd/system/data-sampling-tool.env <<EOF
SERVER_PORT=$SERVER_PORT
EOF
echo "  环境变量已配置"

# 6. 创建systemd服务
echo -e "${YELLOW}[6/6] 创建系统服务...${NC}"
cat > /etc/systemd/system/data-sampling-tool.service <<EOF
[Unit]
Description=Data Sampling Tool Backend Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/data-sampling-tool
EnvironmentFile=/etc/systemd/system/data-sampling-tool.env
ExecStart=/opt/data-sampling-tool/data-sampling-tool
Restart=on-failure
RestartSec=5
StandardOutput=append:/var/log/data-sampling-tool/output.log
StandardError=append:/var/log/data-sampling-tool/error.log

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
echo "  系统服务已创建"

# 7. 配置Nginx
echo -e "${YELLOW}[7/6] 配置Nginx...${NC}"

# 确定协议
if [ "$ENABLE_HTTPS" = "y" ]; then
    PROTOCOL="https"
    LISTEN="443 ssl http2"
else
    PROTOCOL="http"
    LISTEN="80"
fi

cat > /etc/nginx/sites-available/data-sampling-tool <<EOF
server {
    listen $LISTEN;
    server_name $SERVER_DOMAIN;

    # 前端静态文件
    location / {
        root /var/www/data-sampling-tool;
        try_files \$uri \$uri/ /index.html;
        index index.html;
    }

    # 后端API代理
    location /api/ {
        proxy_pass http://localhost:$SERVER_PORT;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;

        # 超时设置（智能解析需要较长时间）
        proxy_connect_timeout 150s;
        proxy_send_timeout 150s;
        proxy_read_timeout 150s;
    }

    # 启用gzip压缩
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;
}
EOF

# 启用站点
ln -sf /etc/nginx/sites-available/data-sampling-tool /etc/nginx/sites-enabled/data-sampling-tool

# 测试Nginx配置
nginx -t
if [ $? -eq 0 ]; then
    systemctl reload nginx
    echo "  Nginx已配置并重载"
else
    echo -e "${RED}Nginx配置测试失败，请检查配置文件${NC}"
    exit 1
fi

# 8. 启动服务
echo -e "${YELLOW}[8/6] 启动服务...${NC}"
systemctl enable data-sampling-tool
systemctl start data-sampling-tool

# 等待服务启动
sleep 3

# 检查服务状态
if systemctl is-active --quiet data-sampling-tool; then
    echo -e "${GREEN}✓ 服务启动成功${NC}"
else
    echo -e "${RED}✗ 服务启动失败${NC}"
    echo "查看日志: journalctl -u data-sampling-tool -f"
    exit 1
fi

# 9. 显示访问信息
echo ""
echo "========================================"
echo -e "${GREEN}部署完成！${NC}"
echo "========================================"
echo ""
echo "访问地址："
echo -e "  ${GREEN}$PROTOCOL://$SERVER_DOMAIN${NC}"
echo ""
echo "管理命令："
echo "  查看状态: sudo systemctl status data-sampling-tool"
echo "  查看日志: sudo journalctl -u data-sampling-tool -f"
echo "  重启服务: sudo systemctl restart data-sampling-tool"
echo "  停止服务: sudo systemctl stop data-sampling-tool"
echo ""
echo "下一步："
echo "  1. 访问上述地址"
echo "  2. 配置LLM（需要API Key）"
echo "  3. 添加数据源"
echo "========================================"
```

***

## 🔧 Nginx配置文件（nginx.conf）

将以下内容保存为 `nginx.conf`：

```nginx
server {
    listen 80;
    server_name your-domain.com;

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

        # 超时设置（智能解析需要较长时间）
        proxy_connect_timeout 150s;
        proxy_send_timeout 150s;
        proxy_read_timeout 150s;
    }

    # 启用gzip压缩
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;
}
```

***

## ✅ 第五部分：部署后配置

### 步骤12：访问系统

浏览器访问：`http://your-server-ip`

### 步骤13：配置LLM

1. 点击"LLM配置"菜单
2. 点击"添加配置"
3. 填写配置信息：
   - **名称**：自定义（如"DeepSeek主配置"）
   - **提供商**：选择 `deepseek` 或 `zhipu`
   - **API Key**：从对应平台获取
     - DeepSeek: <https://platform.deepseek.com/api_keys>
     - 智谱AI: <https://open.bigmodel.cn/usercenter/apikeys>
   - **API Endpoint**：留空（使用默认值）
   - **模型名称**：
     - DeepSeek: `deepseek-chat`
     - 智谱AI: `glm-4`
   - **Temperature**：`0.7`
   - **Max Tokens**：`4096`
4. 点击"测试连接"验证配置
5. 勾选"启用"

### 步骤14：添加数据源

1. 点击"数据源管理"
2. 点击"添加数据源"
3. 填写数据库连接信息：
   - **名称**：自定义
   - **类型**：MySQL/PostgreSQL/SQLite
   - **主机**：数据库服务器地址
   - **端口**：数据库端口（MySQL默认3306）
   - **用户名**：数据库用户名
   - **密码**：数据库密码
   - **数据库名**：数据库名称
4. 点击"测试连接"
5. 保存配置

### 步骤15：测试智能解析

1. 点击"智能解析"
2. 输入自然语言查询，如：
   - "查询北京地区的公司信息"
   - "查找销售额大于100万的企业"
3. 点击"智能解析"
4. 查看解析结果：
   - 数据源选择
   - 表关联关系
   - 筛选条件

***

## 🛠️ 故障排查

### 问题1：后端服务启动失败

```bash
# 查看服务状态
sudo systemctl status data-sampling-tool

# 查看详细日志
sudo journalctl -u data-sampling-tool -n 50 --no-pager
```

**常见原因**：

- 端口被占用：修改 `SERVER_PORT`
- 权限不足：确保使用root或sudo
- Go版本不匹配：检查 `go version`

### 问题2：前端无法访问

```bash
# 检查Nginx状态
sudo systemctl status nginx

# 查看Nginx错误日志
sudo tail -f /var/log/nginx/error.log
```

**常见原因**：

- Nginx配置错误：运行 `nginx -t` 检查
- 静态文件未部署：检查 `/var/www/data-sampling-tool`
- 防火墙阻止：开放80/443端口

### 问题3：智能解析超时

**检查项**：

1. 后端日志是否显示解析成功
2. LLM API Key是否有效
3. 网络连接是否正常
4. 前端超时是否足够（已设置150秒）

### 问题4：数据库权限错误

```bash
# 修改数据库文件权限
sudo chown root:root /opt/data-sampling-tool/data-sampling-tool.db
sudo chmod 644 /opt/data-sampling-tool/data-sampling-tool.db
```

***

## 🔄 更新部署

### 更新应用步骤

```bash
# 1. 本地重新打包（见第一部分）
# 2. 上传新部署包（见第三部分）
# 3. 执行部署脚本（见第四部分）
```

### 回滚到旧版本

```bash
# 查看备份列表
ls -lh /opt/backups/data-sampling-tool/

# 恢复指定版本
sudo systemctl stop data-sampling-tool
cp /opt/backups/data-sampling-tool/data-sampling-tool-20260408_120000 /opt/data-sampling-tool/data-sampling-tool
sudo systemctl start data-sampling-tool
```

***

## 📊 监控与维护

### 查看服务状态

```bash
# 后端服务
sudo systemctl status data-sampling-tool

# Nginx服务
sudo systemctl status nginx

# 实时日志
sudo journalctl -u data-sampling-tool -f
```

### 数据库备份

```bash
# 手动备份
cp /opt/data-sampling-tool/data-sampling-tool.db /opt/backups/data-sampling-tool-manual-$(date +%Y%m%d).db

# 设置自动备份（每天凌晨2点）
(crontab -l 2>/dev/null; echo "0 2 * * * cp /opt/data-sampling-tool/data-sampling-tool.db /opt/backups/data-sampling-tool-auto-$(date +\%Y\%m\%d).db"; ) | crontab -
```

***

## 📞 快速参考

### 完整部署流程

```
本地开发机                    服务器
    │                              │
    ├─ 编译后端 ──────────────┐
    │                              │
    ├─ 构建前端 ──────────────┤
    │                              │
    └─ 打包部署包 ────────────┼─ 安装环境
                                   │
                                   ├─ 上传部署包
                                   │
                                   └─ 执行deploy.sh
                                       ├─ 停止旧服务
                                       ├─ 备份旧版本
                                       ├─ 部署新文件
                                       ├─ 配置Nginx
                                       └─ 启动服务
```

### 关键文件位置

| 文件      | 位置                                               | 说明        |
| ------- | ------------------------------------------------ | --------- |
| 后端可执行文件 | `/opt/data-sampling-tool/data-sampling-tool`     | 主程序       |
| 前端静态文件  | `/var/www/data-sampling-tool/`                   | 静态资源      |
| 数据库文件   | `/opt/data-sampling-tool/data-sampling-tool.db`  | SQLite数据库 |
| Nginx配置 | `/etc/nginx/sites-available/data-sampling-tool`  | Web服务器配置  |
| 系统服务    | `/etc/systemd/system/data-sampling-tool.service` | 服务管理      |
| 环境变量    | `/etc/systemd/system/data-sampling-tool.env`     | 配置参数      |
| 日志文件    | `/var/log/data-sampling-tool/`                   | 运行日志      |
| 备份目录    | `/opt/backups/data-sampling-tool/`               | 版本备份      |

***

## 📝 文档信息

- **文档版本**：v2.0
- **最后更新**：2026-04-08
- **适用环境**：生产环境
- **部署方式**：一键部署（类似Java JAR包部署）

***

## 💡 需要帮助？

如遇到问题，请按以下顺序排查：

1. 查看服务日志：`sudo journalctl -u data-sampling-tool -f`
2. 查看Nginx日志：`sudo tail -f /var/log/nginx/error.log`
3. 检查端口占用：`sudo lsof -i :8081`
4. 检查防火墙：`sudo ufw status`
5. 查看系统日志：`sudo journalctl -xe`

