# tagdata

读写标签与条码承载的数据：GS1 的 AI 数据与 GS1 标识代码、医疗器械的 UDI、RFID 标签的 EPC，以及 NFC 标签的 NDEF 消息。每个操作收一批值（最多 1000 个），按顺序给出每个值的结果：`valid`、发现的问题 `problems` 与读出的内容。值不合法是正常的结果，不是错误；错误只用于整个请求无法处理的情况。`problems` 的取值随标签格式增多，调用方遇到不认识的值，按“因别的原因不合法”处理。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/tagdata`；`tagdata.New(dataDir)` 读数据包目录、实现生成的 `gen.Handler`（`tagdata.Open(dataDir)` 给出 `http.Handler`），launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-tagdata serve --data DIR [--fetch]` 加 `--socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

功能目录分给这个 Gear 的功能：

- GS1 应用标识符解析与生成：GTIN、批号、有效期；SSCC、GLN 校验
- 医疗器械 UDI 解析
- RFID 标签编码：EPC（SGTIN-96 等）
- NFC 的 NDEF 编解码

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## GS1

`parseGs1` 按开头认写法：`(` 是带括号的 AI 数据（值里的 `(` 写成 `\(`）；数字是扫描枪不带符号标识符时送出的元素串，GS（U+001D）作 FNC1；`http://`、`https://` 是 GS1 数字链接 URI；`]` 是带 AIM 符号标识符的扫描数据。每个 AI 的值按 GS1 条码语法词典查长度、字符集与词典给它的全部检查（linter），再查 AI 之间的关系；给出各 AI（日期 AI 另给日期，日为 00 时给年月）与括号、元素串、数字链接三种写法。`checkGs1Key` 按一种标识代码承载它的 AI 查一个值。

检查的内容与顺序照 GS1 Barcode Syntax Engine 1.4.1（Apache-2.0）的 C 代码移植，用例的输入大多取自它的单元测试，结果逐个与它对过（用例文件的 `note` 写明）。与它不同的地方都是有意的：

- 只报第一个问题，与它一样；`problems` 是数组，以后要报全部时不改契约。
- `]E0`（EAN-13、UPC-A）与 `]E4`（EAN-8）的主数据读成 AI 01（补零到 14 位），后面可带 `|]e0` 与复合码；它只当作普通数据。
- `]d1`、`]Q1`、`]J0` 等不带 GS1 数据的符号标识符，内容必须是数字链接 URI，否则报 `not_gs1`；它照普通数据收下。大小写混写的 scheme（`HtTp://`）不是 URI，报 `not_gs1`。
- 两位数的年份按 GS1 General Specifications 7.12 节取世纪（今天往前至多 49 年、往后至多 50 年）；检查日期是否存在时与它一样按固定的 2021 年取世纪，只影响 00 年是否闰年，2050 年以前都按 2000 年。
- 数字链接不做便利字母（`/gtin/` 这类）与零压缩，与它一样。

AI 表是数据包 `gs1syntax`：`data/` 的配方取 GS1 Barcode Syntax Dictionary 2026-01-27 版的 `gs1-syntax-dictionary.txt`，加上 Syntax Engine 1.4.1 的 `lint_mediatype.c`、`lint_packagetype.c` 里的媒介类型（AI 7241）与包装类型（AI 7041）代码表，以及许可证原文（都是 Apache-2.0，来源与 sha256 在 `data/gs1syntax/sources/sources.json`，原文随包带上）。词典按日期发版，新增 AI 时改配方里的版本、重取来源、发新的数据包，不用发 Gear 的新版本。没有装数据包时两个 GS1 操作报 `data_missing`（503）。

国家代码（ISO 3166-1 的数字与两位字母代码）与币种代码（ISO 4217 数字代码）用 Go 库 `biter777/countries` v1.7.5 与 `rmg/iso4217` v1.0.1，不放进数据包（launchpad 不转发 ISO 的整表）。与 Syntax Engine 自带的表不同：前者还认 AN、YU、XK 与 530、891，后者缺 396、924、多 931、932、694；用例不覆盖这些代码。

## UDI

`parseUdi` 读四家发码机构的 UDI，按开头认机构（前面可带 AIM 符号标识符，如 `]d1`）：GS1 是 `parseGs1` 读的各种写法；`+` 是 HIBCC（ANSI/HIBC 2.6）；`=`、`&` 是 ICCBBA 的 ISBT 128（ST-011）；`[)>` 是 ISO/IEC 15434 的消息，格式 06 按 IFA 的数据标识符读，格式 05 里是 GS1 的 AI 数据；`(9N)…` 是 IFA 规定的数据标识符写法。结果给出机构、DI 与生产标识：批号、序列号、有效期（只到月时给年月）、生产日期，ICCBBA 另给捐献识别号（不含两位标志）。

- HIBCC 的 DI 是 UPN（标签商代码、产品号与包装级别，不含“+”与校验字符，2.1.4 节）；主数据与二级数据合在一串时只有末尾一个校验字符（2.2.1.1 节），分开的两个线性条码各自读：只有二级数据的一串报 `missing_di`。日期格式里的小时不给出。
- ICCBBA 不带复合消息头时也读；带头时查结构的个数，指定顺序的消息号（`bbb` 不为 0）不对照 ICCBBA 的 RT017 表，表在 ICCBBA 网站的会员区。DI 必须在第一个，捐献识别号与产品分部码（作序列号）必须有（ST-011 4.1 节）。年份 `cyyjjj` 的世纪位从 2000 年数起（0 是 20xx 年），与 AccessGUDID 一致。
- IFA 查 PPN 的模 97 校验位，PRA 代码 11 的再查其中 PZN 的模 11 校验位；HPC（13）与主 UDI-DI（MA）只查总的校验位。其余数据标识符（数量、价格、URL、NTIN 等）跳过。
- HIBCC 与 IFA 的两位年份都按 2000 至 2099 年（IFA 的规范这样写；HIBCC 没写）。
- 用例与 AccessGUDID 的 parse_udi 对过（用例文件的 `note` 写明不同之处）：GS1 与 ICCBBA 一致；HIBCC 它把校验字符留在批号、序列号里，这里照 HIBCC 的规范去掉。

## EPC

`parseEpc` 按开头认写法：`urn:epc:tag:` 是 EPC Tag URI（可带控制字段 `[att=xNN][umi=B][xpc=xNNNN]`，按这个顺序）；`urn:epc:raw:` 是 EPC Raw URI；`urn:epc:id:` 是 Pure Identity URI；`urn:epc:class:` 是类 URI（lgtin）；其余按十六进制读，即读写器报的 EPC（EPC 存储区从 20h 位起）。结果给出方案、编码方案、过滤值与各种写法，GS1 标识代码的 EPC 另给 GS1 的 AI 数据与数字链接。`encodeEpc` 把 GS1 AI 数据或 Pure Identity URI 写成 EPC，选了编码方案时再写成二进制。都按 GS1 EPC Tag Data Standard（TDS）2.3：

- 二进制编码方案是 TDS 2.0 以前的 22 种（表头 2C 至 41）与 TDS 2.x 的 24 种“+”“++”方案（表头 E6 至 FD，见下一节）；Pure Identity URI 另有没有二进制编码的 ginc、gsin、upui、pgln、bic、imovn。
- 二进制补零到整数个 16 位字后给出（15.1.1）；读不成 EPC 的二进制与 Raw URI 也给出 `binary` 与 `raw_uri`，结果不合法。翻转位为 1 的 Raw URI（带 AFI）不是 EPC，报 `not_epc`。
- 写出的 URI 是规范写法：要转义的字符写成大写的 `%XX`，别的字符不转义；控制字段只写不为 0 的。
- 从 GS1 数据拆标识代码要给 `company_prefix_length`（7.1、7.2）；GTIN-8 的厂商识别代码固定是 `00000` 加前三位（7.3.2），读 SGTIN 时也查；7.3.3 至 7.3.7 的前缀（店内编码、受限流通、优惠券、退款凭证）不做 SGTIN，报 `company_prefix`。EPC 换成的 GS1 数据再按 `parseGs1` 检查，问题照报。
- GRAI、GDTI、SGCN 没有序列部分时没有 EPC，报 `serial_required`。
- usdod-96 的版式 TDS 只指向美国国防部的指南，这里照 TDS 附录 E.3 的例子：4 位过滤值、48 位的 CAGE 或 DoDAAC（8 位 ASCII，5 位的 CAGE 前加空格）、36 位序列号。
- BIC 与 IMO 船舶号还查校验位（ISO 6346 与 IMO 号的规则；TDS 只写了格式）。
- 附录 E.3 的 adi-var 二进制只写到整个十六进制位，这里照 15.1.1 补到整个字。

### TDS 2.x 的“+”与“++”方案

SGTIN+、DSGTIN+、SSCC+、SGLN+、GRAI+、GIAI+、GSRN+、GSRNP+、GDTI+、CPI+、SGCN+、ITIP+ 与它们的“++”：表头之后是 +AIDC 数据切换位、3 位过滤值，DSGTIN 再接优先日期（14.5.3），然后按 15.3 的 Table F 逐个写 EPC 的 AI 的值，“++”方案再接主机名（14.5.16），切换位为 1 时后接 +AIDC 数据。不用分区表，读写都不需要厂商识别代码长度。

- TDS 没有为它们定义 EPC Tag URI 与 Pure Identity URI（12.3.1；GS1 TDT 2.2 也没有这两层）：结果不给 `tag_uri`，`urn:epc:tag:sgtin+:…` 报 `not_epc`。12.3.1 说它们与同一 GTIN 与序列号的 SGTIN-96 等是同一个 EPC，所以请求给了 `company_prefix_length`（或 GTIN 是 GTIN-8）时给出这个 Pure Identity URI；`parseEpc` 为此也收 `company_prefix_length`。
- 读：切换位为 1 时照 15.3 读 +AIDC 数据，剩不到 8 位、或 8 位全 0 而其后不到 72 位就停；切换位为 1 却没有 +AIDC 数据报 `format`。切换位为 0 时 EPC 之后的位不读，与别的方案一样当作填充。读出的 AI 按顺序是 EPC 的 AI、优先日期、+AIDC 数据，再按 `parseGs1` 检查（15.3 要求 +AIDC 数据守 AI 之间的规则）。
- 写：从 GS1 数据写时，EPC 的 AI 之外的全部 AI 按给的顺序写成 +AIDC 数据，切换位随之设置；DSGTIN 的优先日期取第一个在日期类型表里、值为 6 位的 AI（7007 的日期区间不能作优先日期）。
- sgln+、sgln++ 没有 254 时写空值（长度 0），读到空值当作没有 254：TDS 没写，GS1 TDT 2.2 的 SGLN+ 让 254 可省。GRAI、GDTI、SGCN 没有序列部分报 `serial_required`，与 TDS 2.0 以前的方案一样（6.3.4、6.3.8、6.3.10）。
- 编码的选择：变长字母数字照图 14-5 的判定树，URN Code 40 与 base64 都能用时只在 base64 位数更少时用 base64；主机名在 URN Code 40 与带优化序列的 7 位 ASCII 中取位数少的（相等取 URN Code 40），7 位 ASCII 取序列数最少的切分（相同则在每个位置取较长的优化序列）。附录 E.3 的 24 个例子这样写出来与 E.3 逐位相同。
- 超过 31 个字（496 位：PC 的长度只有 5 位，14.6.1.3 的注）报 `not_encodable`。Table F 没有的 AI——03、8014 是 TDS 有意不收的，3954、3955、717、8040 至 8043 是语法词典后来加的——写时报 `not_encodable`，在 +AIDC 数据里读到报 `unknown_ai`。
- “++”的主机名：写时取值本身的数字链接 URI 的主机，不是数字链接 URI 时取 `digital_link_stem` 的主机；只收 `https://`、主机之后不能有 AI 以外的路径（14.5.16），否则报 `hostname`。主机名只用字母、数字、`-`、`.`、`:`：TDS 只要求 82 字符集，别的字符不能出现在 URI 的主机部分，数字链接也读不了。读出的数字链接 URI 用方案里的主机名，不用 `digital_link_stem`。
- Table F 照 TDS 2.3 写进代码，与 GS1 TDT 2.2 的 `TDT_TableF.json` 逐行对过，只有 7254 不同：TDS 印的最长 30 个字符（长度位却是 6 位），TDT 与语法词典（an..40）都是 40，取 40。优化表 B3 里 `.org.cn`、`.net.cn` 的前 7 位印成了 B1 的 0000000，按顺序归入 B3。
- 附录 E.3 有错，用例按对的写（TagDataTranslation 的 `docs/TDS-2.3-Errata.md` 列的相同）：SSCC++、ITIP++ 的例子用了 SSCC+、ITIP+ 的表头 F9、F3，照原样读就是那两个“+”方案，用例两种都有；SGTIN++、DSGTIN++ 的例子里的主机名是 `id.example.com`，不是 E.3 写的 `example.com`。

## NDEF

`parseNdef` 读十六进制写的 NDEF 消息（NFC Forum NDEF 1.0），从第一个记录的头到最后一个记录的末尾。结果给出每个记录的 TNF、类型、ID 与负载，分块的记录（CF）把负载接成一个、给出块数；NFC Forum 的 Text（`T`）、URI（`U`）、Smart Poster（`Sp`）三种记录另给读出的内容。`encodeNdef` 按给的记录写出消息，再照 `parseNdef` 读一遍，结果里有消息、记录与第一个问题。

NFC Forum 的规范要注册才能下载，这里没有原文；规则照 ndeflib 0.3.3（Python，ISC）与 Android 14 的 `android.nfc.NdefRecord` 两个实现读规范的方式，两者不同时取查出问题的一方，用例文件的 `note` 写明哪些用例是从哪一方来的：

- 只有第一个记录带 MB、最后一个带 ME，ME 之后不能再有字节（两者都不看 ME 之后的字节，这里报 `length`：值就是消息本身）。
- TNF 7 是保留值，报 `tnf`（Android 当作 Unknown 收下）；TNF 6 只用在分块记录的后续块（ndeflib 收下）。TNF 0 没有类型、ID 与负载，TNF 5 没有类型，TNF 1 至 4 必须有类型（ndeflib）。
- 分块：后续块是 TNF 6、没有类型与 ID；带 CF 的块不能带 ME；空记录不能分块（Android 的规则；ndeflib 不接块）。
- 类型的写法：well-known 与外部类型的名字用 RFC 2141 的字符，外部类型是“域名:名字”；媒体类型是 RFC 2045 的 `type/subtype`，可带参数；绝对 URI 要有 RFC 3986 的 scheme。ID 只能用 URI 的字符。两个实现都不查这些。
- Text：状态字节的第 6 位是保留位，必须为 0；语言代码 1 至 63 个字符，只用字母、数字与 `-`。UTF-16 的文本没有字节顺序标记时按大端读（Text RTD 的规定；ndeflib 按本机的顺序读），写出时用大端、不加标记。
- URI：缩写代码 0x24 以上是保留值，报 `code`；其余部分是 UTF-8，不能有控制字符（ndeflib）。写出时取开头能匹配的最长缩写。
- 读写器常给出标签的原始内容，用 `container` 指明：`tlv` 是 Type 1、2、5 标签的数据区（Type 2 从第 4 块起，能力容器之后），由 TLV 组成，取第一个 NDEF Message TLV 里的消息；`nlen`、`enlen` 是 Type 4 标签的 NDEF 文件，前面是 2 或 4 字节的长度（哪一种由能力容器的文件控制 TLV 决定）。结果另给取出的 `message`；TLV 或长度不对报 `container`。读法照 Android 14 的 NFC 协议栈（`rw_t2t_ndef.cc`、`rw_t4t.cc`）：Lock、Memory Control TLV 的值必须是 3 字节，Terminator 出现在 NDEF Message TLV 之前就是没有消息，未定义的 TLV 类型报错，NDEF Message TLV 之后的内容不读。Lock、Memory Control TLV 在消息中间划出的保留区不剔除：要按绝对地址算，值里没有块号；NTAG21x 等常见标签的保留区都在用户区之外。
- Smart Poster：里面是一条完整的 NDEF 消息，必须恰好一个 URI 记录；标题同一种语言只能一个，动作、大小、类型记录各至多一个（ndeflib 只查 URI 记录的个数）；图标是 `image/`、`video/` 的媒体记录，别的记录不读。写出时的顺序照 ndeflib：URI、标题、动作、图标、大小、类型。

## 性能目标

服务的需求：launchpad 在同一进程里调，用在扫码录入、收货与成批导入上，一次请求最多 1000 个值，要求与界面的一次往返相比可以忽略。

- 每个值的耗时 2 µs 以内，一次 1000 个值的请求 2 ms 以内；
- 每个值分配的内存 2 KiB 以内；
- 整个包的常驻内存 1 MiB 以内（AI 表约 0.3 MiB，TDS 2.x 各 AI 的 Table F 编码约 0.14 MiB）。

## 候选与选择

每个候选先跑共用的用例，只有全部用例都对的才有资格；合格的里面比实测的耗时、CPU、分配与常驻内存。用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`，对比程序在 [`bench/compare/`](bench/compare/)（单独的模块，候选库不进这个 Gear 的依赖）。

- AI 元素串比自己的代码、Syntax Engine（经 cgo 调它的 C 库，源码原样放在 `bench/gs1engine/`）与三个 Go 库，比合不合法与读出的 AI 和值；数字链接 URI 只有 Syntax Engine 能比；标识代码比自己的代码、Syntax Engine 与两个只算校验位的 Go 库。
- EPC 二进制比自己的代码与两个只读几种 96 位方案的 Go 库（`intel/rsp-sw-toolkit-im-suite-tagcode` 只读 SGTIN，`iomz/gosstrak` 的 tdt 包读 SGTIN-96、SSCC-96、GRAI-96、GIAI-96），比读出的 Pure Identity URI；EPC 与 GS1 数据没有可比的 Go 库。
- NDEF 消息与记录类型比自己的代码与 `ZaparooProject/go-pn532` 的 ndef 包（另几个 Go 库与这里差得太远，`candidates.yaml` 写了原因），比读出的记录与 Text、URI、Smart Poster 的内容；标签容器（TLV、NLEN）不比，go-pn532 的 ndef 包不读它们。
- UDI 没有可比的 Go 库：Go 没有解析 HIBCC、ISBT 128 或 IFA 的库；AccessGUDID 的 parse_udi 是网络服务，只用来核对用例。
- Syntax Engine 的常驻内存只量到 Go 的堆，C 库自己分配的不在内。
- AI 元素串：自己写（照 Syntax Engine 1.4.1 的 C 代码移植），约 0.47 µs、295 B。Syntax Engine 约 0.51 µs，但 113 个用例里有 3 个不同（不把 `]E0`、`]E4` 的主数据读成 AI 01，`]J0` 等不带 GS1 数据的符号标识符照普通数据收下），还要 cgo；三个 Go 库都错得多：`galenzo17/gs1-go` 错 17 个，`SolaTyolo/go-gs1` 错 49 个，`adippel/gs1engine-go` 错 73 个。
- 数字链接 URI：自己写，约 0.55 µs；Syntax Engine 约 0.60 µs，把大小写混写的 scheme（`HtTp://`）也当作 URI。没有 Go 库读写数字链接 URI。
- 标识代码：自己写，与 AI 元素串共用每个 AI 的检查，约 0.24 µs；Syntax Engine 也全对，约 0.57 µs，慢约 2.3 倍；两个 Go 库更快（0.04–0.12 µs），但只算部分代码的校验位，34 个用例各错 14 个。
- AI 元素串与数字链接量了两次（原始输出在 [`bench/results/2026-12-05-4b57a72/`](bench/results/2026-12-05-4b57a72/) 与 [`bench/results/2026-12-05-260a56b/`](bench/results/2026-12-05-260a56b/)；第二次另一个会话的程序约占 1.1–1.3 个核）：
  - 提交 4b57a72：AI 元素串约 0.96 µs、524 B，数字链接约 0.72 µs，都比 Syntax Engine 慢（0.50、0.59 µs）。剖析显示多出的部分不是检查本身必需的：每个值每个分量都按名字找检查函数、字符集检查经闭包逐字符查表，数字链接每次都把路径与查询参数切成新的切片、每次都重排各主键的限定符序列。
  - 提交 260a56b 把每个分量的检查在读词典时解析一次，字符集改为按字节查表，数字链接的切分与转义不再复制没有转义的部分：AI 元素串 0.47 µs、295 B，数字链接 0.55 µs，都与 Syntax Engine 相当或更快。行为不变：用例与 Syntax Engine 单元测试里的 566 个输入的结果都与改之前相同。
  - 代价是常驻内存从约 309 KB 增到约 369 KB（编好的每个分量的检查），仍在 1 MiB 的目标以内。
- UDI：自己写，约 0.51 µs、283 B。没有解析 HIBCC、ISBT 128 或 IFA 的 Go 库；AccessGUDID 的 Parse UDI API 是网络服务，只作核对的参照（它不读 IFA 与 ICCBBA 的复合消息头，HIBCC 把校验字符留在批号与序列号里）。量了两次（原始输出在 [`bench/results/2026-12-05-1ee5316/`](bench/results/2026-12-05-1ee5316/) 与 [`bench/results/2026-12-05-37a38a7/`](bench/results/2026-12-05-37a38a7/)；第二次另一个会话的程序约占 1.1–1.3 个核）：提交 1ee5316 约 0.75 µs、350 B；提交 37a38a7 把 HIBCC、ISBT 128、IFA 的字符集检查改为按字节查表、IFA 的数据标识符不再用正则表达式读，并用上 AI 元素串的优化，降到 0.51 µs，用例结果不变。
- EPC 二进制：自己写，约 1.6 µs、902 B，是唯一读全 22 种二进制编码方案、28 个用例全对的；两个 Go 库更快（`intel/rsp-sw-toolkit-im-suite-tagcode` 约 0.91 µs，`iomz/gosstrak` 约 0.13 µs），但只读一种或四种方案，28 个用例分别错 23 个与 20 个，`tagcode` 还把过滤值 3 当作不合法、SGTIN-198 只收正好 25 字节。量了两次（原始输出在 [`bench/results/2026-12-05-036734a/`](bench/results/2026-12-05-036734a/) 与 [`bench/results/2026-12-05-532a76d/`](bench/results/2026-12-05-532a76d/)；两次另一个会话的程序约占 1.1–1.2 个核）：提交 036734a 约 2.0 µs、984 B，剖析显示十六进制先写成小写再整串转大写、每次转义都现场处理字符集合、按位逐个读二进制；提交 532a76d 一次写出大写十六进制、转义按字节查表、按字节成段读位，降到 1.6 µs，用例结果不变。
- EPC 二进制（TDS 2.x 的“+”“++”方案）：自己写，52 个用例全对，每个值约 1.97 µs、分配 987 B（测时别的程序约占 1.5 个核，原始输出在 `bench/results/2026-12-05-b1784fd/`）；时间大半花在共用的 GS1 数据检查上。代价是常驻内存从约 380 KB 增到约 517 KB（启动时建好每个 AI 的 Table F 编码），仍在 1 MiB 的目标以内。没有读写这些方案的 Go 库（上面两个 Go 库只读 TDS 2.0 以前的几种）；TagDataTranslation 4.0.0（C#）读写全部方案，但是 Business Source License 1.1，生产使用要买商业许可；GS1 自己的 EPC Translator 是商业库。用例与附录 E.3、图 15-1、15-4 的例子对过。
- EPC 与 GS1 数据：自己写，约 2.0 µs、1154 B（两次相同）；没有从 GS1 数据写 EPC 的 Go 库。约一半时间是两次 `parseGs1` 的检查：一次读请求里的 GS1 数据，一次检查 EPC 换成的 GS1 数据并给出它的括号、元素串与数字链接写法（请求里 EPC 装不下的 AI，如有效期，不在其中）；第二次省掉就要另写一套生成这些写法的代码，同一件事两份实现，所以保留。
- NDEF 消息：自己写，约 0.41 µs、597 B，70 个用例全对；`ZaparooProject/go-pn532` 约 0.37 µs，快约 10%，但 70 个用例错 31 个（不接分块的记录，不查 MB、ME 与 TNF 对类型的要求）。NDEF 记录类型：自己写，约 0.49 µs，40 个用例全对；go-pn532 约 0.26 µs，但没有 Smart Poster，UTF-16 的文本不转换，40 个用例错 23 个。它快出的部分正是没做的检查与转换。量了两次，原始输出在 [`bench/results/2026-12-05-e8e11c2/`](bench/results/2026-12-05-e8e11c2/)（另一个会话的程序约占 1.3–1.7 个核）；之后加的标签容器只在 `container` 不是 `message` 时才走，量过的路径没有变。

## 版本

Go 1.27.4。发布打 `vX.Y.Z` 标签，数据包打 `data/<名字>/<版本>` 标签。契约按语义化版本：契约有破坏性改动就升主版本。

## 许可证

Apache-2.0。
