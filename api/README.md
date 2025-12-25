# UGCServer

# 创建文件命令
```
// 创建repository
go run cmd/cli.go  gen:repository --pool=数据库名 --tablename=表名
如：go run cmd/cli.go  gen:repository --pool=ugc --tablename=ugc_sys_cfg

// 创建MVC业务文件
go run cmd/cli.go gen:mvc --model=模块名 --tablename=表名
如：go run cmd/cli.go gen:mvc --model=sys_cfg --tablename=ugc_sys_cfg

```