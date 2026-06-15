# sakiko

`sakiko` 是一个命令行自选股票监测程序。第一版使用腾讯行情快照接口，不需要 API key，支持 A 股、港股和美股的基础报价监测。

## 安装

```bash
go build -o sakiko .
```

## 使用

添加自选股：

```bash
./sakiko add 600519 "贵州茅台" --below 1300 --above 1500
./sakiko add 00700 "腾讯控股" --below 450
./sakiko add AAPL --below 250
```

查看一次：

```bash
./sakiko list
./sakiko quote 600519 AAPL 00700
```

持续监测：

```bash
./sakiko watch --interval 10s --bell
```

删除：

```bash
./sakiko remove 600519
```

查看配置文件位置：

```bash
./sakiko path
```

默认配置文件是 `~/.sakiko/watchlist.json`。也可以用 `--config PATH` 或环境变量 `SAKIKO_CONFIG` 指定。

## 符号格式

支持几种常见输入方式：

| 市场 | 示例 |
| --- | --- |
| 沪市 A 股 | `600519`、`600519.SH`、`sh600519` |
| 深市 A 股 | `000001`、`000001.SZ`、`sz000001` |
| 港股 | `00700`、`0700.HK`、`hk00700` |
| 美股 | `AAPL`、`AAPL.US`、`usAAPL` |

提示：行情源可能有延迟或临时不可用，输出只适合监控提醒，不构成投资建议。
