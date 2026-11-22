![GitHub Repo stars](https://img.shields.io/github/stars/WShihan/blblcd?style=plastic) ![GitHub repo size](https://img.shields.io/github/repo-size/WShihan/blblcd?style=plastic) ![GitHub last commit](https://img.shields.io/github/last-commit/WShihan/blblcd?style=plastic) ![GitHub](https://img.shields.io/github/license/WShihan/blblcd?style=plastic) ![GitHub top language](https://img.shields.io/github/languages/top/WShihan/blblcd?style=plastic)

---

<p align="center">
<img src="./example/blblcd.png" alt="blblcd" style="width:3em;margin: 0px auto" /></p>

blblcd（Bilibili Comment Dowloader），一款基于 [bilibili-API-collect](https://github.com/SocialSisterYi/bilibili-API-collect) 的B站视频评论下载工具。

🗂️ 仓库： [Codeberg](https://codeberg.org/wsh233/blblcd) | [GitHub](https://github.com/WShihan/blblcd)



🎉 特点

- 使用方便，仅包含一个可执行文件，无需安装其他依赖。
- 下载单/多个视频评论，可按热评/时间顺序。
- 下载最新一期视频
- 下载指定UP主视频的评论，可按投稿时间/收藏/播放顺序。
- 下载子评论，可下载隐藏评论和“楼中楼”评论。
- 下载评论中的图片，可将图片下载到本地同时将链接写入csv。
- 地图统计，支持评论统计输出为地图展示。
- 跨平台，支持Mac，Linux， Windows。



🔔 请留意

- 这是一个命令行程序，没有图形化界面。
- 若爬取结果数量不对只有十几条评论和网页上看到的数量不一致，那么很大概率是cookie失效导致。
- 评论的 IP 属地（location）需要有效的登录 cookie 才会返回；B站仅对 2022-07-25 之后发布的评论提供该字段。若日志提示「cookie 未登录」或大量评论缺少 location，请更新 cookie。
- 已存在的 CSV 不会自动更新旧行的 location；修复 cookie 后如需补齐，请删除对应 CSV 或换一个输出目录重新爬取。
- CSV 默认输出 **UTF-8（带 BOM）**，Excel/WPS 可以直接正常显示中文；如需 GBK，使用 `--csv-encoding gbk`。GBK 是旧编码，无法表示 emoji、日文和部分生僻字，这些字符会被替换，一般不建议使用。
- 目前以维护已有功能为主，该工具基本符合本人需求，暂不接受新增功能开发请求。当然如果你发现已有功能出现bug，欢迎提交issue，我将尽力去解决。



爬取评论信息如下：

```text
	Uname         名称
	Sex           性别
	Content       评论内容
	Rpid          评论id
	Oid           评论区id
	Bvid          视频bv
	Mid           发送者id
	Parent        父级评论
	Fansgrade     是否粉丝标签
	Ctime         评论时间戳
	Like          喜欢数
	Following     是否关注
	Current_level 当前等级
	Location      位置
```



## 效果

![mapping](./example/mapping.png)

![image-20240816044237687](https://md-1301600412.cos.ap-nanjing.myqcloud.com/pic/typora/image-20240816044237687.png)



## 使用

### 下载blblcd

根据系统类型，下载预编译好的[二进制文件](https://github.com/WShihan/blblcd/releases/latest) 。

如需在智能体中使用blblcd，可点击下载[skill文档](./SKILL.md)。



### 需要准备

- cookie ：必须
- mid ：up主编号，当查找up视频时必须
- bvid：稿件视频编号，当单独下载单个/多个视频评论时必须

然后到[release](https://github.com/WShihan/blblcd/releases/latest) 页面下载操作系统对应的二进制可执行文件。



#### 获取Cookie

登录[哔哩哔哩 ](https://www.bilibili.com/)，按住`F12`进入开发者工具页面，选择`网络`，点击其中任意一条请求，（最好是XHR或Fetch类型的请求）查看请求头，将Cookie值复制后，在本地保存为text文件（最好是与blblcd放置于同一个目录下，命名为cookie.text，程序会自动读取）。

![cookie](./example/cookie.png)

#### 获取up主mid

进入up主页，浏览器地址栏上将会显示mid，复制它，例如下面链接里的mid为`112233445`。

![mid](./example/mid.png)

#### 获取视频bvid

进入视频页面，查看浏览器地址栏，URL第二段就是bvid，例如`BV1Cm421T7Zg`

![image-20240607212158235](https://md-1301600412.cos.ap-nanjing.myqcloud.com/pic/typora/image-20240607212158235.png)



## 使用命令

在终端输入`-h`查看所有命令，参数及其简写。

```bash
./blblcd -h
```

### 示例

#### 单个/多个视频

基础

```bash
blblcd video BV1VJ4m1jk34K
```

多个视频

```bash
blblcd video BV1VJ4m1jk34K  BV1sdfVJ4m1jksdf
```

开启下载评论中的图片

```bash
blblcd video BV1VJ4m1jk34K --img-download
```

指定评论按`回复`顺序

```bash
blblcd video BV1VJ4m1jk34K --corder 2
```

指定`cookie`文件位置

```bash
blblcd video BV1VJ4m1jk34K --cookie /path/to/cookiefile.text  --corder 2
```

输出位置

```bash
blblcd video BV1VJ4m1jk34K --corder 2 --output path/to/output
```

#### CSV 编码（Excel 打开乱码）

默认使用 **UTF-8 + BOM**，Excel/WPS 可直接打开，不会再把中文识别成乱码。

如果确实需要 GBK：

```bash
blblcd video BV1VJ4m1jk34K --csv-encoding gbk
```

注意：GBK 无法表示 emoji、日文和部分生僻字，这些字符会被替换掉；除非目标软件只支持 GBK，否则建议保持默认的 UTF-8。

#### up视频列表

基础（默认获取前三页，一页30条视频）

```bash
blblcd up 123344555
```

指定`cookie`

```bash
blblcd up 123344555 --cookie /path/to/cookiefile.text
```

视频列表顺序，按`最多收藏`

```bash
blblcd up 123344555 --skip 3 --pages 5 --vorder stow
```

固定页数

```bash
blblcd up 123344555 --pages 5
```

忽略页数，跳过前三页后获取5页，即4-8页

```bash
blblcd up 123344555 --skip 3 --pages 5
```

输出位置

```bash
blblcd up 123344555  --output output/path
```

并发数量

```bash
blblcd up 123344555  --workers 10
```

#### 速度与并发

- `--workers` 同时控制视频级并发和单个视频内的请求并发（默认 5）。
- 主评论接口单页最多返回 30 条；楼中楼会并发拉取，主评论下一页会与当前页的楼中楼处理重叠请求。
- `--max-delay` 是每次请求前随机延迟的最大秒数（默认 1，`0` 表示不延迟）。

网络状况较好时，可以适当提高并发、降低延迟：

```bash
blblcd video BV1VJ4m1jk34K --workers 8 --max-delay 0.3
```

如果出现 `412`、`-799` 等风控提示，请降低 `--workers`、提高 `--max-delay`，并确认 cookie 仍然有效。

#### 输出地图统计

```bash
blblcd video BV1VJ4m1jk34K --mapping
```



## FAQ

### 评论没有 IP 属地？

- IP 属地来自 `reply_control.location`，**只有登录态请求才会返回**；程序会在确认 cookie 已登录后才把 Cookie 发给主评论接口。
- B站只对 **2022-07-25 之后**发布的评论返回 IP 属地，更早的评论本来就没有。
- 程序结束时会输出缺少 location 的评论数量，并区分「cookie 未登录」和「旧评论」两种情况。
- 如果已有 CSV 中的 location 是空的，重新运行不会覆盖旧行；请删除该 CSV 或指定新的 `--output` 重新下载。




## 声明

- 源代码仅供交流学习使用，切勿用于违法犯罪。
- 使用该工具请遵守`Bilibili`相关规定。
- blblcd不会保存或泄露`Cookie`，请放心食用。



[![start_history](https://api.star-history.com/svg?repos=WShihan/blblcd&type=Date)](https://star-history.com/#WShihan/blblcd&Date)