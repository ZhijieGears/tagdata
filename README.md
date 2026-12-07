# tagdata

读写标签与条码承载的数据：GS1 的 AI 数据与 GS1 标识代码、医疗器械的 UDI、RFID 标签的 EPC，以及 NFC 标签的 NDEF 消息。每个操作收一批值（最多 1000 个），按顺序给出每个值的结果：`valid`、发现的问题 `problems` 与读出的内容。值不合法是正常的结果，不是错误；错误只用于整个请求无法处理的情况。`problems` 的取值随标签格式增多，调用方遇到不认识的值，按“因别的原因不合法”处理。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)。
- Go：`github.com/ZhijieGears/tagdata`；`tagdata.New(dataDir, config)` 读数据包目录、实现生成的 `gen.Handler` 并给出它的加载单位（`tagdata.Open(dataDir, config)` 给出 `http.Handler`），launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 加载单位：`gs1syntax`（数据包与由它建的 AI 表，除 NDEF 外的操作都用）与 `epc`（EPC 的编码表，只有 EPC 的两个操作用）；默认启动时加载，配置的 `lazy` 可以改成第一次用到时（gearkit 的 README）。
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

AI 表是数据包 `gs1syntax`：`data/` 的配方取 GS1 Barcode Syntax Dictionary 2026-01-27 版的 `gs1-syntax-dictionary.txt`，加上 Syntax Engine 1.4.1 的 `lint_mediatype.c`、`lint_packagetype.c` 里的媒介类型（AI 7241）与包装类型（AI 7041）代码表，以及许可证原文（都是 Apache-2.0，来源与 sha256 在 `data/gs1syntax/sources/sources.json`，原文随包带上）。词典按日期发版，新增 AI 时改配方里的版本、重取来源、先发新的数据包，再改清单指向它、发 Gear 的末位版本（launchpad `docs/platform/gears.md` 3.3 节）。这张表不设更新周期（配方的 `Updates`），所以不报可能过期：词典的说明只写规范改了就发新的修订，没有固定的周期，2022 至 2026 年的标签一年一到四个不等；General Specifications 按年编号（Release 26.0 于 2026 年 1 月批准），但它的文件与变更通知页（https://ref.gs1.org/standards/genspecs/gscn/）都没写发布周期，词典也不随它发版。来源没写内容管到哪一天，不设 `covers`。没有装数据包时两个 GS1 操作报 `data_missing`（503）。

国家代码（ISO 3166-1 的数字与两位字母代码）用 Go 库 `biter777/countries` v1.7.5；币种代码（ISO 4217 数字代码）是 `ops/currency.go` 里的常量，只带数字代码、字母代码与小数位数，不带名称，取自 SIX 作为维护机构发布的 ISO 4217 list one（`list-one.xml`，Pblshd 2026-09-17，178 个代码）。用代码做校验不是转载 ISO 的表，launchpad 只不带名称与整表。ISO 4217 改动时照新的 list one 改常量，发 Gear 的末位版本。与 Syntax Engine 自带的表不同：`biter777/countries` 还认 AN、YU、XK 与 530、891；用例不覆盖这些代码。

## UDI

`parseUdi` 读四家发码机构的 UDI，按开头认机构（前面可带 AIM 符号标识符，如 `]d1`）：GS1 是 `parseGs1` 读的各种写法；`+` 是 HIBCC（ANSI/HIBC 2.6）；`=`、`&` 是 ICCBBA 的 ISBT 128（ST-011）；`[)>` 是 ISO/IEC 15434 的消息，格式 06 按 IFA 的数据标识符读，格式 05 里是 GS1 的 AI 数据；`(9N)…` 是 IFA 规定的数据标识符写法。结果给出机构、DI 与生产标识：批号、序列号、有效期（只到月时给年月）、生产日期，ICCBBA 另给捐献识别号（不含两位标志）。

- HIBCC 的 DI 是 UPN（标签商代码、产品号与包装级别，不含“+”与校验字符，2.1.4 节）；主数据与二级数据合在一串时只有末尾一个校验字符（2.2.1.1 节），分开的两个线性条码各自读：只有二级数据的一串报 `missing_di`。日期格式里的小时不给出。
- ICCBBA 不带复合消息头时也读；带头时查结构的个数，指定顺序的消息号（`bbb` 不为 0）不对照 ICCBBA 的 RT017 表，表在 ICCBBA 网站的会员区。DI 必须在第一个，捐献识别号与产品分部码（作序列号）必须有（ST-011 4.1 节）。年份 `cyyjjj` 的世纪位从 2000 年数起（0 是 20xx 年），与 AccessGUDID 一致。
- IFA 查 PPN 的模 97 校验位，PRA 代码 11 的再查其中 PZN 的模 11 校验位；HPC（13）与主 UDI-DI（MA）只查总的校验位。其余数据标识符（数量、价格、URL、NTIN 等）跳过。
- HIBCC 与 IFA 的两位年份都按 2000 至 2099 年（IFA 的规范这样写；HIBCC 没写）。
- 用例与 AccessGUDID 的 parse_udi 的回答逐条比（`tests/sources/accessgudid-parse-udi.json`）：GS1 与 ICCBBA 它读的都一致；HIBCC 它把校验字符留在批号、序列号里，这里照 HIBCC 的规范去掉；它不查校验位、字符集与长度，这些不合法的值它照样给出字段。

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

## 候选与选择

服务的需求：launchpad 在同一进程里调，用在扫码录入、收货与成批导入上，一次请求最多 1000 个值，要求与界面的一次往返相比可以忽略。加载（启动时，提交 5d1884e，gearkit go/v0.5.1）：`gs1syntax` 单位约 0.72 ms、常驻约 0.34 MB，`epc` 单位约 0.21 ms、0.14 MB，全部一起约 1.2 ms、0.49 MB。

每个部分比过哪些候选、读数、用途与为什么选了自己的实现，都在 [`candidates.yaml`](candidates.yaml)；对比程序在 [`bench/compare/`](bench/compare/)（单独的模块，候选库不进这个 Gear 的依赖；每个候选一个 `bench/adapt/<候选>`），原始输出在 `bench/results/`，用 devkit 的 `gearbench` 量。跑 bench 要 C 编译器：Syntax Engine 的 C 源码原样放在 `bench/gs1engine/`，经 cgo 调用。

差分参照的输出存在 [`tests/sources/`](tests/sources/)，每个参照与它比的用例文件一份，开头的头部 `reference` 写参照的名字（`name`，与 `candidates.yaml` 里的候选名一字不差）、确切版本（`version`）、运行环境（`runtime`）与调用方式（`settings`）；`reference_test.go` 逐条与用例比：每个用例一条，条目的 `differs` 写明参照答得不同的字段与理由、`skip` 写明整条不比的理由，缺用例、重复、没写理由、写了不同却一致的，测试都报错。只有 Syntax Engine 的由 Go 程序重新生成（`bench/` 下 `go run ./vectors`，要 C 编译器；手写的 `differs` 与 `skip` 按用例保留）；别的参照要 Python 或网络服务，只存它们的输出，改了用例要按头部 `settings` 写的调用另跑一次补上新的条目。

- `gs1-syntax-engine-parse-gs1.json`、`gs1-syntax-engine-check-gs1-key.json`：Syntax Engine 1.4.1（C，经 cgo）读每个用例；比合不合法，都合法时比括号写法与数字链接；标识代码放进它的 AI 读，只比合不合法。
- `epcpy-parse-epc.json`、`epcpy-encode-epc.json`：epcpy 0.1.8（CPython 3.14.4）读 TDS 2.0 以前方案的二进制、把带括号的元素串写成 EPC；比合不合法与 Pure Identity URI。URI、“+”“++”方案与要写成二进制的用例跳过。
- `ndeflib-parse-ndef.json`、`ndeflib-encode-ndef.json`：ndeflib 0.3.3（CPython 3.14.4）读每个不带标签容器的消息、写每个用例的记录；比合不合法，都合法时比记录或写出的字节。
- `accessgudid-parse-udi.json`：AccessGUDID Parse UDI API v3（2026-12-06 的回答）读 GS1、HIBCC、ICCBBA 的用例；比合不合法，都合法时比 DI 与各生产标识。

跟随的上游（每个部分都是自己的实现）：GS1 的三个部分与 UDI 的 GS1 部分照 GS1 条码语法词典（https://github.com/gs1/gs1-syntax-dictionary，AI 表是数据包 `gs1syntax`）与 GS1 Barcode Syntax Engine（https://github.com/gs1/gs1-syntax-engine）移植，词典每打一个新的日期标签就建新版的数据包，Syntax Engine 每次发布对照它的改动，换上新版本重跑 `bench/vectors` 与测试；EPC 照 GS1 的 EPC Tag Data Standard 与 Tag Data Translation 的文件（https://ref.gs1.org/standards/tds/），GS1 发布新版时对照；UDI 的 HIBCC、ICCBBA、IFA 照各自的规范（`candidates.yaml` 的 `refs`），每年对照一次有没有新版，同时向 AccessGUDID 补问新的用例；NDEF 照 NFC Forum 的规范，规则不明处照 ndeflib 与 Android 的 `NdefRecord`，Android 每年的大版本发布时对照这两处的改动。

- 结论：每个部分都选自己的实现，复查时都判定足够强（用例全过，每个值 0.15–2.0 µs，一次 1000 个值的请求最多约 2 ms）。别的实现要么用例错得多（Go 库只做一部分格式或检查），要么要 cgo（Syntax Engine），要么是别的语言、要另起服务（epcpy、ndeflib），要么许可不能用（TagDataTranslation 是 BUSL-1.1）。
- 波动：同一份代码两轮之间相差 1–4%；几次测量时另一个会话的程序约占 1.1–1.7 个核（提交 5d1884e 量 GS1 标识代码时占 3.0 与 2.0 个核，两个候选都高约 15–25%，比值不变），读数照记，差别都远大于波动。
- 什么时候该复测：改了共用的 GS1 检查（AI 元素串、标识代码、UDI、EPC 都经过它）、EPC 的位读写或 NDEF 的解析；出现读全 TDS 2.x 方案、许可又能用的实现；Syntax Engine 出新版时核对用例并重比 AI 元素串与数字链接。

## 版本

Go 1.27.4。发布打 `vX.Y.Z` 标签，数据包打 `data/<名字>/<版本>` 标签。契约按语义化版本：契约有破坏性改动就升主版本。

从 0.3.1 升到 0.4.0：HTTP 契约与各操作的结果没有改动（`ops/` 没有改），升中位版本是因为 Gear 换到 gearkit go/v0.5.1，在进程内直接调的项目要一起把 gearkit 升到 v0.5（同一个程序里一个库只有一个版本）。它带来的变化：进程内打开时数据目录是 `.gears/data/tagdata`；`gearkit.Config` 多了经 `needs` 调用的 Gear 的目录与配置；`/healthz` 列出可能过期的数据包（`gs1syntax` 不设更新周期，不会列出）；单独运行的 `serve` 多了 `--need-data` 与 `--need-models`。

## 许可证

Apache-2.0。
