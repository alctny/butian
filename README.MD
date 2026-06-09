# 補天

Butian - The Data Patching & Emergency Import CLI

一個快速的數據庫導入工具


- TODO:

  - [ ] 目的數據支持 MSSQL Oracle MySQL PostgreSQL
  - [ ] 源數據支持 Excel CSV
  - [ ] 允許從一個數據庫導入到另一個數據庫
  - [ ] 預檢查:
      - [ ] 判斷字段和列名能否正確對應
      - [ ] 判斷字段和列數據類型能否對應
      - [ ] 自定義數據範圍判定(大於,小於,枚舉)
      - [ ] All-or-Nothing 全部成功或全部失敗
      - [ ] 支持反向導出數據到 Excel
      - [ ] 使用 TUI 繪製進度條
      - [ ] 支持指定 Excel 表格之外的字段的取值

```yaml
DB:
  dbtyp: mssql
  dsn: 'server=36.108.172.219;database=mydatabase;integrated security=true;'
  dsn:
    host: 127.0.0.1
    port: 2253
    user: sa
    password: 0000
    sid: g3server # oracle only
    winuser: adminitract # 主機身份驗證
  engin:
    concurrency: 10 # 併發數
    batch_size: 1000 # 每个事务包含的最大数据量
checker:
  mode: fast # fast: 只要发现问题立刻回报并中断 full: 检查所有错误最后回报
# insert 和 update 都要支持同時指定多個文件, 因此必須是對象數組
insert:
  - file: inport-data.xlsx
    mirror:
      - dst: gender
        res: 性别
        constraint:
          - not-null # not-null unit
        menu:
          - man
          - women
    fill:
      - guid: newid()
      - create: getdate()
    faild: delete from yw_kck
uppdate:
  file: inport-data.xlsx
# 除了全部寫入到一個文件, 可以直接引入外部文件
include:
  - insert-ywkck.yaml
  - update-ywkck.yaml
trans:
  # 傳輸, 從一個數據庫搬移到另外一個數據庫
log:
  dir: debug/
  lv: debug
```


- 自动安装数据表的约束检查 Excel 中的约束
