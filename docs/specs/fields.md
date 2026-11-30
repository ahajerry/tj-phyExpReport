# 字段目录

对应 `src/structured-experiments.ts` 的当前表单配置。读数为字符串数组，参数为字符串；表中的初始数量与前端范围不是全部后端约束，跨字段校验及旧输入见 [实验规则](experiments.md)。所有未声明的范围仍由后端校验。

## 阴极射线示波器（oscilloscope）

| data 字段 | 含义 | 输入单位 | 初始数量 | 可选标记 |
| --- | --- | --- | --- | --- |
| `voltage_scale` | 波形电压档位 Sy；顺序：方波、正弦波、三角波、半波 | V/div | 4 | 否 |
| `voltage_divisions` | 峰峰值纵向跨度 NU；顺序：方波、正弦波、三角波、半波 | div | 4 | 否 |
| `time_scale` | 波形时基档位 Sx；顺序：方波、正弦波、三角波、半波 | ms/div | 4 | 否 |
| `period_divisions` | 单周期横向跨度 NT；顺序：方波、正弦波、三角波、半波 | div | 4 | 否 |
| `reference_frequency` | 李萨如法 X 参考频率 fx | kHz | 4 | 否 |
| `ny` | 垂直线切点数 ny | 个 | 4 | 否 |
| `nx` | 水平线切点数 nx | 个 | 4 | 否 |

## 声速测定（speed-of-sound）

| data 字段 | 含义 | 输入单位 | 初始数量 | 可选标记 |
| --- | --- | --- | --- | --- |
| `resonance` | 共振干涉法位置 | mm | 20 | 否 |
| `phase` | 相位比较法位置 | mm | 20 | 否 |

| parameters 字段 | 含义 | 单位 | 初始值 | 配置范围 |
| --- | --- | --- | --- | --- |
| `caliper_error` | 游标卡尺仪器误差 Δl | mm | `0.02` | > 0 |
| `room_temperature` | 室温（两种方法共用） | °C | 空 | > -273 |
| `res_frequency` | 共振干涉法信号频率 | Hz | 空 | > 0 |
| `res_frequency_error` | 共振干涉法频率误差 Δf | Hz | 空 | ≥ 0 |
| `phase_frequency` | 相位比较法信号频率 | Hz | 空 | > 0 |
| `phase_frequency_error` | 相位比较法频率误差 Δf | Hz | 空 | ≥ 0 |

这里的频率和频率误差是界面单位 Hz；API parameters 与浏览器保存值仍用 kHz（40000 Hz 对应 40）。前端精确换算，报告显示 Hz。

## 空气比热容比的测定（heat-capacity-ratio）

| data 字段 | 含义 | 输入单位 | 初始数量 | 可选标记 |
| --- | --- | --- | --- | --- |
| `diameter_initial` | 直径初读数 | mm | 5 | 否 |
| `diameter_final` | 直径末读数 | mm | 5 | 否 |
| `time_100` | 100T 总时长 | s | 5 | 否 |

| parameters 字段 | 含义 | 单位 | 初始值 | 配置范围 |
| --- | --- | --- | --- | --- |
| `mass_g` | 小球质量 | g | 空 | 大于零 |
| `volume_l` | 储气瓶容积 | L | `2.650` | 大于零 |
| `pressure_start_kpa` | 起始大气压 | kPa | 空 | 大于零 |
| `pressure_end_kpa` | 终止大气压 | kPa | 空 | 大于零 |
| `mass_error_g` | 质量仪器误差 | g | 空 | 非负 |
| `pressure_error_kpa` | 气压仪器误差 | kPa | 空 | 非负 |

## 密立根油滴实验（millikan）

| data 字段 | 含义 | 输入单位 | 初始数量 | 可选标记 |
| --- | --- | --- | --- | --- |
| `current_voltage` | 当前电压 | V | 32 | 是 |
| `balance_voltage` | 平衡电压 | V | 32 | 否 |
| `fall_time` | 下降时间 | s | 32 | 否 |
| `instrument_charge` | 仪器电荷量 | C | 32 | 是 |

`parameters` 为 `{}`；32 行为表单容量，实际输入边界见 [实验规则](experiments.md)。

## 用扭摆法测定物体转动惯量（moment-of-inertia）

| data 字段 | 含义 | 输入单位 | 初始数量 | 可选标记 |
| --- | --- | --- | --- | --- |
| `size_cylinder_cm` | 圆柱直径 | cm | 3 | 否 |
| `size_tube_inner_cm` | 圆筒内径 | cm | 3 | 否 |
| `size_tube_outer_cm` | 圆筒外径 | cm | 3 | 否 |
| `size_ball_cm` | 圆球直径 | cm | 3 | 否 |
| `size_rod_cm` | 细杆长度 | cm | 3 | 否 |
| `time_disk` | 载物圆盘 | s / 20 周期 | 3 | 否 |
| `time_cylinder` | 实心圆柱 | s / 10 周期 | 3 | 否 |
| `time_tube` | 空心圆筒 | s / 10 周期 | 3 | 否 |
| `time_ball` | 木球 | s / 10 周期 | 3 | 否 |
| `time_rod` | 金属细杆 | s / 10 周期 | 3 | 否 |
| `slider_time_5` | 滑块距轴 5 cm | s / 5 周期 | 3 | 否 |
| `slider_time_10` | 滑块距轴 10 cm | s / 5 周期 | 3 | 否 |
| `slider_time_15` | 滑块距轴 15 cm | s / 5 周期 | 3 | 否 |
| `slider_time_20` | 滑块距轴 20 cm | s / 5 周期 | 3 | 否 |

| parameters 字段 | 含义 | 单位 | 初始值 | 配置范围 |
| --- | --- | --- | --- | --- |
| `mass_cylinder_kg` | 圆柱质量 | kg | 空 | > 0 |
| `mass_tube_kg` | 圆筒质量 | kg | 空 | > 0 |
| `mass_ball_kg` | 圆球质量 | kg | 空 | > 0 |
| `mass_rod_kg` | 细杆质量 | kg | 空 | > 0 |
| `slider_mass_1_kg` | 滑块1质量 | kg | 空 | > 0 |
| `slider_mass_2_kg` | 滑块2质量 | kg | 空 | > 0 |
| `slider_pair_inertia_scaled` | 两滑块绕质心转轴的转动惯量（装置给定值，必填） | ×10⁻⁴ kg·m² | 无 | > 0 |

## 金属丝杨氏模量的测定（young-modulus）

| data 字段 | 含义 | 输入单位 | 初始数量 | 可选标记 |
| --- | --- | --- | --- | --- |
| `load_up` | 加载标尺像位置 | cm | 10 | 否 |
| `load_down` | 卸载标尺像位置 | cm | 10 | 否 |
| `diameter_initial` | 直径初读数 | mm | 5 | 否 |
| `diameter_final` | 直径末读数 | mm | 5 | 否 |

| parameters 字段 | 含义 | 单位 | 初始值 | 配置范围 |
| --- | --- | --- | --- | --- |
| `mass_step_kg` | 每级质量增量 | kg | `0.500` | 未声明 |
| `preload_kg` | 预载质量 | kg | `0` | 未声明 |
| `wire_length_cm` | 金属丝长度 L | cm | 空 | 未声明 |
| `mirror_distance_cm` | 镜尺距离 D | cm | 空 | 未声明 |
| `lever_arm_cm` | 光杠杆臂长 K | cm | 空 | 未声明 |
| `gravity_ms2` | 当地重力加速度 | m/s² | `9.794` | 未声明 |
| `reference_modulus_pa` | 参考杨氏模量 | Pa | `1.85e11` | 未声明 |
| `diameter_error_mm` | 测微计仪器误差 Δ仪 | mm | `0.004` | 未声明 |
| `scale_error_cm` | 逐差位移仪器误差 Δ仪 | cm | `0.05` | 未声明 |

## 用波尔共振仪研究物体受迫振动（forced-vibration）

| data 字段 | 含义 | 输入单位 | 初始数量 | 可选标记 |
| --- | --- | --- | --- | --- |
| `free_angle` | 自由振动振幅 | ° | 10 | 否 |
| `free_period` | 自由振动周期 | s | 10 | 否 |
| `damped_peak` | 阻尼振动峰值 | ° | 10 | 否 |
| `damped_time_10` | 阻尼振动 10T 计时 | s | 1 | 否 |
| `drive_period` | 受迫振动驱动周期 | s | 15 | 否 |
| `amplitude` | 稳定振幅 | ° | 15 | 否 |
| `phase` | 相位滞后角读数 α | ° | 15 | 否 |

| parameters 字段 | 含义 | 单位 | 初始值 | 配置范围 |
| --- | --- | --- | --- | --- |
| `damping_setting` | 阻尼档位 | 档 | 空 | 未声明 |

## 透镜焦距的测量（focal-length）

| 字段 | 含义 | 单位 | 数量 |
| --- | --- | --- | --- |
| `single_object` | 物距像距法物屏位置 | mm | 3 |
| `single_lens` | 物距像距法透镜位置 | mm | 3 |
| `single_image` | 物距像距法像屏位置 | mm | 3 |
| `bessel_object` | 共轭法物屏位置 | mm | 3 |
| `bessel_image` | 共轭法像屏位置 | mm | 3 |
| `bessel_lens_large` | 共轭法成大像时透镜位置 | mm | 3 |
| `bessel_lens_small` | 共轭法成小像时透镜位置 | mm | 3 |
| `auto_object` | 自准直法物屏位置 | mm | 3 |
| `auto_lens` | 自准直法透镜位置 | mm | 3 |

当前表单不选择位置方向。旧 `position_direction` 参数的接受范围及计算含义见 [实验规则](experiments.md)。

## 共用封面

姓名、学号、组号、日期可留空；字段名和长度约束统一见 [API](api.md)。

## 第九章综合性自选实验

新增配置来源为 [`src/chapter9-experiments.ts`](../../src/chapter9-experiments.ts)，生成 Go 与 MCP 目录的命令为 `node scripts/mcp-catalog.mjs`，`--check` 检查同步。以下数量为每列初始值及允许范围，同组等长、各组独立，全部读数字段必填。计算、常量与报告要求统一见[第九章规则](chapter9.md)。

### 固体声速测量及内部缺陷检测（9.4）（solid-ultrasound）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `steel_thickness_mm` | 钢试样厚度 d | mm | 3 | 3–60 | 钢：低衰减材料 |
| `steel_first_us` | 发射至第一次底面回波 t₁ | μs | 3 | 3–60 | 钢：低衰减材料 |
| `steel_interval_us` | 相邻底面回波间隔 t₂ | μs | 3 | 3–60 | 钢：低衰减材料 |
| `organic_thickness_1_mm` | 有机玻璃厚度 d₁ | mm | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `organic_thickness_2_mm` | 有机玻璃厚度 d₂ | mm | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `organic_first_1_us` | d₁ 对应一次回波 t₁ | μs | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `organic_first_2_us` | d₂ 对应一次回波 t₂ | μs | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `defect_thickness_mm` | 含孔试块厚度 | mm | 3 | 1–60 | 钢中横穿孔定位 |
| `defect_echo_us` | 发射至缺陷回波时刻 | μs | 3 | 1–60 | 钢中横穿孔定位 |
| `bottom_echo_us` | 发射至底面回波时刻 | μs | 3 | 1–60 | 钢中横穿孔定位 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `steel_reference_ms` | 钢纵波参考声速 | m/s | 5900 | > 0 |
| `organic_reference_ms` | 有机玻璃纵波参考声速 | m/s | 2700 | > 0 |

### 固体声速测量及内部缺陷检测（9.43）（solid-ultrasound-advanced）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `steel_thickness_mm` | 钢试样厚度 d | mm | 3 | 3–60 | 钢：低衰减材料 |
| `steel_first_us` | 发射至第一次底面回波 t₁ | μs | 3 | 3–60 | 钢：低衰减材料 |
| `steel_interval_us` | 相邻底面回波间隔 t₂ | μs | 3 | 3–60 | 钢：低衰减材料 |
| `organic_thickness_1_mm` | 有机玻璃厚度 d₁ | mm | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `organic_thickness_2_mm` | 有机玻璃厚度 d₂ | mm | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `organic_first_1_us` | d₁ 对应一次回波 t₁ | μs | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `organic_first_2_us` | d₂ 对应一次回波 t₂ | μs | 3 | 3–60 | 有机玻璃：高衰减材料 |
| `defect_thickness_mm` | 含孔试块厚度 | mm | 3 | 1–60 | 钢中横穿孔定位 |
| `defect_echo_us` | 发射至缺陷回波时刻 | μs | 3 | 1–60 | 钢中横穿孔定位 |
| `bottom_echo_us` | 发射至底面回波时刻 | μs | 3 | 1–60 | 钢中横穿孔定位 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `steel_reference_ms` | 钢纵波参考声速 | m/s | 5900 | > 0 |
| `organic_reference_ms` | 有机玻璃纵波参考声速 | m/s | 2700 | > 0 |

### 弦线振动研究实验（string-vibration）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `mode_number` | 波腹数 n | 个 | 5 | 3–60 | 共振频率与波腹数 |
| `mode_frequency_hz` | 共振频率 | Hz | 5 | 3–60 | 共振频率与波腹数 |
| `length_cm` | 两劈尖间弦长 | cm | 5 | 3–60 | 共振频率与弦长 |
| `length_frequency_hz` | 共振频率（n=1） | Hz | 5 | 3–60 | 共振频率与弦长 |
| `tension_kgf` | 张力 | kgf | 5 | 3–60 | 共振频率与张力 |
| `tension_frequency_hz` | 共振频率（n=1） | Hz | 5 | 3–60 | 共振频率与张力 |
| `density_g_m` | 弦线线密度 | g/m | 6 | 3–60 | 共振频率与线密度 |
| `density_max_kgf` | 该弦线标签最大张力 | kgf | 6 | 3–60 | 共振频率与线密度 |
| `density_frequency_hz` | 共振频率（n=1） | Hz | 6 | 3–60 | 共振频率与线密度 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `common_density_g_m` | 前三组共同线密度 | g/m | 空 | > 0 |
| `common_tension_kgf` | 波腹数、弦长两组共同张力 | kgf | 空 | > 0 |
| `common_max_kgf` | 前三组弦线标签最大张力 | kgf | 空 | > 0 |
| `mode_length_cm` | 变波腹数组固定弦长 | cm | 空 | > 0 |
| `tension_length_cm` | 变张力组固定弦长 | cm | 空 | > 0 |
| `density_length_cm` | 变线密度组固定弦长 | cm | 空 | > 0 |
| `density_tension_kgf` | 变线密度组固定张力 | kgf | 空 | > 0 |

### 单摆实验（simple-pendulum）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `angle_deg` | 摆角 θ | ° | 6 | 3–60 | 固定摆长，改变摆角（双周期 2T） |
| `angle_time_1` | 双周期 2T第 1 次 | s | 6 | 3–60 | 固定摆长，改变摆角（双周期 2T） |
| `angle_time_2` | 双周期 2T第 2 次 | s | 6 | 3–60 | 固定摆长，改变摆角（双周期 2T） |
| `angle_time_3` | 双周期 2T第 3 次 | s | 6 | 3–60 | 固定摆长，改变摆角（双周期 2T） |
| `angle_time_4` | 双周期 2T第 4 次 | s | 6 | 3–60 | 固定摆长，改变摆角（双周期 2T） |
| `angle_time_5` | 双周期 2T第 5 次 | s | 6 | 3–60 | 固定摆长，改变摆角（双周期 2T） |
| `length_m` | 总摆长 L（悬点至球心） | m | 6 | 3–60 | 小摆角，改变摆长（单周期 T） |
| `length_time_1` | 单周期 T第 1 次 | s | 6 | 3–60 | 小摆角，改变摆长（单周期 T） |
| `length_time_2` | 单周期 T第 2 次 | s | 6 | 3–60 | 小摆角，改变摆长（单周期 T） |
| `length_time_3` | 单周期 T第 3 次 | s | 6 | 3–60 | 小摆角，改变摆长（单周期 T） |
| `length_time_4` | 单周期 T第 4 次 | s | 6 | 3–60 | 小摆角，改变摆长（单周期 T） |
| `length_time_5` | 单周期 T第 5 次 | s | 6 | 3–60 | 小摆角，改变摆长（单周期 T） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `string_length_m` | 固定摆长实验的摆线长 L₁ | m | 空 | > 0 |
| `ball_radius_m` | 摆球半径 r | m | 空 | > 0 |
| `small_angle_deg` | 改变摆长实验的摆角（小于 3°） | ° | 空 | > 0 |
| `reference_g` | 参考重力加速度 | m/s² | 9.794 | > 0 |

### 金属比热容的测定（metal-specific-heat）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `time_s` | 采样时刻 t | s | 15 | 8–500 | 完整温度—时间曲线 |
| `temperature_c` | 水温 T | °C | 15 | 8–500 | 完整温度—时间曲线 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `container_mass_g` | 量热器内筒（含搅拌器）质量 | g | 空 | > 0 |
| `metal_mass_g` | 金属块质量 | g | 空 | > 0 |
| `total_mass_g` | 内筒、水与金属块总质量 | g | 空 | > 0 |
| `metal_initial_c` | 金属块初温 T₁（室温） | °C | 空 | > -273.15 |
| `mix_start_s` | 混合开始时刻 | s | 空 | ≥ 0 |
| `mix_end_s` | 混合结束时刻 | s | 空 | ≥ 0 |
| `water_heat_j_gk` | 水的比热容 | J/(g·K) | 4.19 | > 0 |
| `container_heat_j_gk` | 内筒比热容 | J/(g·K) | 0.900 | > 0 |
| `reference_heat_j_gk` | 待测金属的参考比热容 | J/(g·K) | 空 | > 0 |

### 金属热膨胀系数测量实验（metal-thermal-expansion）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `set_temperature_c` | 设定温度 | °C | 8 | 3–60 | 各温度平衡点 |
| `temperature_c` | 实测温度 | °C | 8 | 3–60 | 各温度平衡点 |
| `indicator_mm` | 千分表读数 | mm | 8 | 3–60 | 各温度平衡点 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `initial_length_mm` | 金属棒初始长度 L₀ | mm | 500 | > 0 |
| `reference_alpha` | 参考线膨胀系数 | 1/°C | 1.66e-5 | > 0 |

### 旋转液体物理特性研究实验（rotating-liquid）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `height_rpm` | 转速 | r/min | 6 | 3–60 | 高度差法测 g |
| `height_difference_cm` | 最高与最低液面高度差 | cm | 6 | 3–60 | 高度差法测 g |
| `slope_rpm` | 转速 | r/min | 8 | 3–60 | 斜率法测 g |
| `spot_distance_mm` | 入射与反射光点距离 BC | mm | 8 | 3–60 | 斜率法测 g |
| `focus_rpm` | 转速 | r/min | 12 | 3–60 | 焦距与转速 |
| `focus_position_mm` | 焦点距屏幕底端位置 x | mm | 12 | 3–60 | 焦距与转速 |
| `focus_offset_mm` | 屏幕底端高于液面顶点距离 Δh | mm | 12 | 3–60 | 焦距与转速 |
| `twist_deg` | 张丝扭转角 | ° | 5 | 3–60 | 粘滞系数 |
| `viscosity_rpm_1` | 转速第 1 次 | r/min | 5 | 3–60 | 粘滞系数 |
| `viscosity_rpm_2` | 转速第 2 次 | r/min | 5 | 3–60 | 粘滞系数 |
| `viscosity_rpm_3` | 转速第 3 次 | r/min | 5 | 3–60 | 粘滞系数 |
| `bucket_radius_mm` | 圆桶内半径 R₁ | mm | 5 | 3–60 | 粘滞系数 |
| `cylinder_radius_mm` | 悬柱半径 R₂ | mm | 5 | 3–60 | 粘滞系数 |
| `immersed_length_mm` | 圆柱浸入深度 L | mm | 5 | 3–60 | 粘滞系数 |
| `bottom_gap_mm` | 圆柱底面到桶底距离 Δz | mm | 5 | 3–60 | 粘滞系数 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `bucket_diameter_cm` | 测 g 时圆桶内径 D | cm | 空 | > 0 |
| `screen_height_mm` | 水平屏幕距桶底 H | mm | 空 | > 0 |
| `liquid_height_mm` | 静止液面距桶底 h | mm | 空 | ≥ 0 |
| `wire_modulus_gpa` | 张丝切变模量 G | GPa | 空 | > 0 |
| `wire_radius_mm` | 张丝半径（不是直径） | mm | 空 | > 0 |
| `wire_length_cm` | 张丝长度 L′ | cm | 空 | > 0 |
| `temperature_c` | 液体温度 | °C | 空 | > -273.15 |
| `reference_g` | 参考重力加速度 | m/s² | 9.794 | > 0 |
| `reference_viscosity_pas` | 该温度液体参考粘度（自行查表） | Pa·s | 空 | > 0 |

### 液体表面张力系数的测量实验（surface-tension）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `ring_outer_mm` | 吊环外径 | mm | 5 | 3–60 | 吊环尺寸 |
| `ring_inner_mm` | 吊环内径 | mm | 5 | 3–60 | 吊环尺寸 |
| `ring_pull_reading` | 拉脱时最大拉力仪表示数 | 仪表单位 | 5 | 3–60 | 吊环拉脱 |
| `bubble_sigma_mn_m` | 最大气泡法仪器表面张力读数 | mN/m | 5 | 3–60 | 最大气泡压力法 |
| `pendant_sigma_mn_m` | 悬滴法仪器 IFTAV 读数 | mN/m | 5 | 3–60 | 悬滴法 |
| `rotor_radius_px` | 气泡圆柱半径 | px | 1 | 1–60 | 旋转滴法 |
| `rotor_length_px` | 气泡总长 | px | 1 | 1–60 | 旋转滴法 |
| `scale_pixels` | 标尺对应像素长度 | px | 1 | 1–60 | 旋转滴法 |
| `scale_length_mm` | 标尺实际长度 | mm | 1 | 1–60 | 旋转滴法 |
| `rotor_rpm` | 旋转速度 | r/min | 1 | 1–60 | 旋转滴法 |
| `plate_force_mn` | 吊板净表面拉力（已扣重力） | mN | 0 | 0–60 | 吊板法（可选，接触角为零且刚接触液面） |
| `plate_perimeter_mm` | 吊板润湿周长 | mm | 0 | 0–60 | 吊板法（可选，接触角为零且刚接触液面） |
| `drop_pressure_pa` | 液滴最大压差（已扣静水压） | Pa | 0 | 0–60 | 液滴压力上升法（可选） |
| `drop_radius_mm` | 毛细管半径 | mm | 0 | 0–60 | 液滴压力上升法（可选） |
| `sessile_sigma_mn_m` | 停滴法仪器表面张力 | mN/m | 0 | 0–60 | 停滴法（可选） |
| `sessile_angle_deg` | 停滴法仪器接触角 | ° | 0 | 0–60 | 停滴法（可选） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `water_temperature_c` | 水温（经验式适用 10–60°C） | °C | 空 | ≥ 10 |
| `room_temperature_c` | 室温 | °C | 空 | > -273.15 |
| `calibration_mass_g` | 传感器标定砝码质量 | g | 空 | > 0 |
| `calibration_reading` | 挂砝码仪表示数（仪表已归零） | 仪表单位 | 空 | > 0 |
| `ring_weight_reading` | 吊环在空气中的仪表示数 | 仪表单位 | 空 | ≥ 0 |
| `liquid_density_kg_m3` | 液体密度（对应水温） | kg/m³ | 空 | > 0 |
| `density_difference_kg_m3` | 旋转滴界面密度差 | kg/m³ | 空 | > 0 |
| `gravity_ms2` | 重力加速度 | m/s² | 9.794 | > 0 |

### X 射线衍射实验（xray-diffraction）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `nacl_order` | NaCl 衍射级次 | 级 | 3 | 3–60 | NaCl 布拉格衍射 |
| `nacl_alpha_deg` | Kα 峰 θ | ° | 3 | 3–60 | NaCl 布拉格衍射 |
| `nacl_beta_deg` | Kβ 峰 θ | ° | 3 | 3–60 | NaCl 布拉格衍射 |
| `lif_order` | LiF 衍射级次 | 级 | 3 | 3–60 | LiF 晶面间距 |
| `lif_alpha_deg` | LiF Kα 峰 θ | ° | 3 | 3–60 | LiF 晶面间距 |
| `bare_thickness_mm` | 铝片厚度 | mm | 7 | 3–60 | 无滤片吸收 |
| `bare_rate_s` | 计数率（按实际计数时间求平均） | 1/s | 7 | 3–60 | 无滤片吸收 |
| `zr_thickness_mm` | 铝片厚度 | mm | 7 | 3–60 | Zr 滤片吸收 |
| `zr_rate_s` | 计数率（按实际计数时间求平均） | 1/s | 7 | 3–60 | Zr 滤片吸收 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `nacl_lattice_pm` | NaCl 晶格常数 a=2d | pm | 564.02 | > 0 |
| `alpha_reference_pm` | 钼靶 Kα 参考波长 | pm | 71.08 | > 0 |
| `beta_reference_pm` | 钼靶 Kβ 参考波长 | pm | 63.09 | > 0 |

### 光电效应和普朗克常量的测定实验（photoelectric-effect）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `iv_voltage_v` | 阳极—阴极电压 UAK | V | 26 | 3–500 | 五波长伏安曲线 |
| `iv_current_365` | 365.0 nm 电流 | ×10⁻¹⁰ A | 26 | 3–500 | 五波长伏安曲线 |
| `iv_current_404` | 404.7 nm 电流 | ×10⁻¹⁰ A | 26 | 3–500 | 五波长伏安曲线 |
| `iv_current_435` | 435.8 nm 电流 | ×10⁻¹⁰ A | 26 | 3–500 | 五波长伏安曲线 |
| `iv_current_546` | 546.1 nm 电流 | ×10⁻¹⁰ A | 26 | 3–500 | 五波长伏安曲线 |
| `iv_current_577` | 577.0 nm 电流 | ×10⁻¹⁰ A | 26 | 3–500 | 五波长伏安曲线 |
| `aperture_mm` | 光阑孔径 | mm | 3 | 3–60 | 电流与光阑孔径 |
| `aperture_current` | 电流 | ×10⁻¹⁰ A | 3 | 3–60 | 电流与光阑孔径 |
| `distance_mm` | 入射距离 L | mm | 6 | 3–60 | 电流与距离 |
| `distance_current` | 电流 | ×10⁻¹⁰ A | 6 | 3–60 | 电流与距离 |
| `cutoff_wavelength_nm` | 实填滤片波长 λ | nm | 5 | 3–60 | 截止电压与频率 |
| `cutoff_voltage_v` | 截止时仪器 UAK 原始读数 | V | 5 | 3–60 | 截止电压与频率 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `iv_aperture_mm` | 伏安曲线所用孔径 | mm | 4 | > 0 |
| `iv_distance_mm` | 伏安曲线入射距离 | mm | 400 | > 0 |
| `aperture_voltage_v` | 变光阑实验 UAK | V | 20 | 由后端校验 |
| `aperture_distance_mm` | 变光阑实验距离 | mm | 400 | > 0 |
| `distance_voltage_v` | 变距离实验 UAK | V | 20 | 由后端校验 |
| `distance_aperture_mm` | 变距离实验孔径 | mm | 4 | > 0 |

### 光谱实验（optical-spectrum）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `mercury_wavelength_nm` | 扫描波长 | nm | 15 | 5–500 | 汞灯选定单谱线扫描 |
| `mercury_intensity` | 实测强度 | 仪器相对单位 | 15 | 5–500 | 汞灯选定单谱线扫描 |
| `led_wavelength_nm` | 扫描波长 | nm | 15 | 5–500 | LED 单谱线扫描 |
| `led_intensity` | 实测强度 | 仪器相对单位 | 15 | 5–500 | LED 单谱线扫描 |
| `balmer_n` | 跃迁上能级 n | 整数 | 6 | 3–60 | 氢灯巴尔末线系 |
| `balmer_wavelength_nm` | 实测谱线波长 | nm | 6 | 3–60 | 氢灯巴尔末线系 |
| `balmer_intensity` | 实测谱线强度 | 仪器相对单位 | 6 | 3–60 | 氢灯巴尔末线系 |
| `isotope_h_nm` | 同一跃迁氢波长 | nm | 0 | 0–60 | 氢氘同位素位移（可选） |
| `isotope_d_nm` | 同一跃迁氘波长 | nm | 0 | 0–60 | 氢氘同位素位移（可选） |
| `nuclear_mass_ratio` | 氘核/质子质量比（计算所用假设） | 倍 | 0 | 0–60 | 氢氘同位素位移（可选） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `reference_rydberg_m_inv` | 参考里德伯常数（讲义印值，可修订） | 1/m | 10973731.568549 | > 0 |

### 三线摆实验（trifilar-pendulum）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `suspension_diameter_cm` | 悬盘直径 D₁ | cm | 3 | 3–60 | 悬盘与悬点几何 |
| `vertical_height_cm` | 上下盘垂直间距 H | cm | 3 | 3–60 | 悬盘与悬点几何 |
| `lower_side_cm` | 下盘三悬点三角形边长 a | cm | 3 | 3–60 | 悬盘与悬点几何 |
| `upper_side_cm` | 上盘三悬点三角形边长 b | cm | 3 | 3–60 | 悬盘与悬点几何 |
| `ring_inner_cm` | 圆环内径 | cm | 3 | 3–60 | 物体几何尺寸 |
| `ring_outer_cm` | 圆环外径 | cm | 3 | 3–60 | 物体几何尺寸 |
| `disk_diameter_cm` | 待测圆盘直径 | cm | 3 | 3–60 | 物体几何尺寸 |
| `cylinder_diameter_cm` | 小圆柱直径 | cm | 3 | 3–60 | 物体几何尺寸 |
| `groove_diameter_cm` | 定位槽直径 | cm | 3 | 3–60 | 物体几何尺寸 |
| `time_empty` | 空悬盘累计计时 | s | 4 | 3–60 | 累计周期计时 |
| `time_ring` | 悬盘加圆环累计计时 | s | 4 | 3–60 | 累计周期计时 |
| `time_pair` | 悬盘加两圆柱累计计时 | s | 4 | 3–60 | 累计周期计时 |
| `time_disk` | 悬盘加圆盘累计计时 | s | 4 | 3–60 | 累计周期计时 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `mass_empty_g` | 悬盘质量 | g | 空 | > 0 |
| `mass_ring_g` | 圆环质量 | g | 空 | > 0 |
| `mass_pair_g` | 两圆柱总质量（不是单个） | g | 空 | > 0 |
| `mass_disk_g` | 待测圆盘质量 | g | 空 | > 0 |
| `cycles_empty` | 空盘累计周期数 | 周期 | 10 | > 0 |
| `cycles_ring` | 加圆环累计周期数 | 周期 | 10 | > 0 |
| `cycles_pair` | 加两圆柱累计周期数 | 周期 | 10 | > 0 |
| `cycles_disk` | 加圆盘累计周期数 | 周期 | 10 | > 0 |
| `gravity_ms2` | 当地重力加速度 | m/s² | 9.794 | > 0 |

### 正常色散中的科希方程验证（cauchy-dispersion）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `apex_1_deg` | 第一位置游标1 | ° | 3 | 3–60 | 棱镜外转角法测顶角 |
| `apex_1p_deg` | 第一位置游标2 | ° | 3 | 3–60 | 棱镜外转角法测顶角 |
| `apex_2_deg` | 第二位置游标1 | ° | 3 | 3–60 | 棱镜外转角法测顶角 |
| `apex_2p_deg` | 第二位置游标2 | ° | 3 | 3–60 | 棱镜外转角法测顶角 |
| `wavelength_nm` | 谱线波长 | nm | 6 | 5–7 | 最小偏向角与折射率 |
| `initial_1_deg` | 入射方向游标1 | ° | 6 | 5–7 | 最小偏向角与折射率 |
| `initial_2_deg` | 入射方向游标2 | ° | 6 | 5–7 | 最小偏向角与折射率 |
| `line_1_deg` | 最小偏向位置游标1 | ° | 6 | 5–7 | 最小偏向角与折射率 |
| `line_2_deg` | 最小偏向位置游标2 | ° | 6 | 5–7 | 最小偏向角与折射率 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `vernier_error_arcmin` | 单次游标读数误差限（按实际仪器填写） | 角分 | 空 | ≥ 0 |

### 环境噪声测量及统计分析（environmental-noise）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `traffic_level_db` | A 测点瞬时 A 声级（按采集顺序） | dB(A) | 300 | 300–300 | 交通噪声 300 次原始读数 |
| `distance_edge_m` | 距道路边界距离 | m | 5 | 3–500 | B 测点距离衰减 |
| `distance_leq_db` | 实测等效 A 声级 | dB(A) | 5 | 3–500 | B 测点距离衰减 |
| `grid_x_m` | 测点本地横坐标 | m | 15 | 3–500 | 昼间区域等大网格普查 |
| `grid_y_m` | 测点本地纵坐标 | m | 15 | 3–500 | 昼间区域等大网格普查 |
| `grid_leq_db` | 网格中心实测等效 A 声级 | dB(A) | 15 | 3–500 | 昼间区域等大网格普查 |
| `grid_duration_s` | 该点实际测量时长 | s | 15 | 3–500 | 昼间区域等大网格普查 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `vehicle_count` | A 测点同次 25 min 观察车流总数 | 辆 | 空 | ≥ 0 |
| `traffic_edge_m` | A 测点距道路边界距离 | m | 0.2 | ≥ 0 |
| `lane_center_offset_m` | 道路边界至所取车道中心距离 | m | 空 | > 0 |
| `distance_duration_s` | B 测点每点实际连续测量时长 | s | 1200 | > 0 |
| `grid_limit_db` | 本次昼间声功能区比较限值（按课程指定） | dB(A) | 空 | 由后端校验 |
| `calibration_traffic_before_db` | 交通噪声测前声校准器读数 | dB | 空 | 由后端校验 |
| `calibration_traffic_after_db` | 交通噪声测后声校准器读数 | dB | 空 | 由后端校验 |
| `calibration_grid_before_db` | 区域普查测前声校准器读数 | dB | 空 | 由后端校验 |
| `calibration_grid_after_db` | 区域普查测后声校准器读数 | dB | 空 | 由后端校验 |

### 理想真空二极管特性研究实验（vacuum-diode）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `iv_voltage_v` | 阳极电压 Ua | V | 11 | 3–500 | 空间电荷区伏安特性 |
| `iv_current_ua` | 阳极电流 Ia | μA | 11 | 3–500 | 空间电荷区伏安特性 |
| `heat_voltage_v` | 阳极电压 Ua | V | 9 | 3–500 | 五档灯丝：肖特基外推 |
| `heat_current_550_ua` | 灯丝 550 mA 的阳极电流 | μA | 9 | 3–500 | 五档灯丝：肖特基外推 |
| `heat_current_600_ua` | 灯丝 600 mA 的阳极电流 | μA | 9 | 3–500 | 五档灯丝：肖特基外推 |
| `heat_current_650_ua` | 灯丝 650 mA 的阳极电流 | μA | 9 | 3–500 | 五档灯丝：肖特基外推 |
| `heat_current_700_ua` | 灯丝 700 mA 的阳极电流 | μA | 9 | 3–500 | 五档灯丝：肖特基外推 |
| `heat_current_750_ua` | 灯丝 750 mA 的阳极电流 | μA | 9 | 3–500 | 五档灯丝：肖特基外推 |
| `magnetic_coil_a` | 励磁电流 Is | A | 31 | 6–500 | 磁控法四档阳极电压 |
| `magnetic_current_2_ua` | 阳极 2 V 时的阳极电流 | μA | 31 | 6–500 | 磁控法四档阳极电压 |
| `magnetic_current_3_ua` | 阳极 3 V 时的阳极电流 | μA | 31 | 6–500 | 磁控法四档阳极电压 |
| `magnetic_current_4_ua` | 阳极 4 V 时的阳极电流 | μA | 31 | 6–500 | 磁控法四档阳极电压 |
| `magnetic_current_5_ua` | 阳极 5 V 时的阳极电流 | μA | 31 | 6–500 | 磁控法四档阳极电压 |
| `energy_coil_ma` | 励磁电流 Is（等 Is² 间隔） | mA | 21 | 21–21 | 零阳极电压：能量分布 |
| `energy_current_ua` | 阳极电流 IPi | μA | 21 | 21–21 | 零阳极电压：能量分布 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `iv_filament_ma` | 伏安组实际灯丝电流 | mA | 800 | > 0 |
| `iv_fit_start` | 空间电荷线性段首行 | 行号 | 1 | > 0 |
| `iv_fit_end` | 空间电荷线性段末行 | 行号 | 11 | > 0 |
| `anode_length_mm` | 阳极有效长度 l | mm | 15 | > 0 |
| `anode_radius_mm` | 阳极内半径（不是直径） | mm | 4.5 | > 0 |
| `magnetic_filament_ma` | 磁控组实际灯丝电流 | mA | 700 | > 0 |
| `energy_filament_ma` | 零电压能量分布组实际灯丝电流 | mA | 750 | > 0 |
| `coil_turns` | 励磁线圈总匝数 N | 匝 | 580 | > 0 |
| `coil_half_length_mm` | 励磁线圈半长度 l | mm | 20 | > 0 |
| `coil_inner_mm` | 励磁线圈内半径 | mm | 22 | > 0 |
| `coil_outer_mm` | 励磁线圈外半径 | mm | 28 | > 0 |
| `reference_em` | 参考电子比荷绝对值 | C/kg | 1.75882e11 | > 0 |
| `reference_work_ev` | 钨参考逸出功（讲义） | eV | 4.54 | > 0 |
| `magnetic_2_plateau_start` | 2 V 平台首行 | 行号 | 1 | > 0 |
| `magnetic_2_plateau_end` | 2 V 平台末行 | 行号 | 3 | > 0 |
| `magnetic_2_drop_start` | 2 V 陡降首行 | 行号 | 8 | > 0 |
| `magnetic_2_drop_end` | 2 V 陡降末行 | 行号 | 12 | > 0 |
| `magnetic_3_plateau_start` | 3 V 平台首行 | 行号 | 1 | > 0 |
| `magnetic_3_plateau_end` | 3 V 平台末行 | 行号 | 3 | > 0 |
| `magnetic_3_drop_start` | 3 V 陡降首行 | 行号 | 8 | > 0 |
| `magnetic_3_drop_end` | 3 V 陡降末行 | 行号 | 12 | > 0 |
| `magnetic_4_plateau_start` | 4 V 平台首行 | 行号 | 1 | > 0 |
| `magnetic_4_plateau_end` | 4 V 平台末行 | 行号 | 3 | > 0 |
| `magnetic_4_drop_start` | 4 V 陡降首行 | 行号 | 8 | > 0 |
| `magnetic_4_drop_end` | 4 V 陡降末行 | 行号 | 12 | > 0 |
| `magnetic_5_plateau_start` | 5 V 平台首行 | 行号 | 1 | > 0 |
| `magnetic_5_plateau_end` | 5 V 平台末行 | 行号 | 3 | > 0 |
| `magnetic_5_drop_start` | 5 V 陡降首行 | 行号 | 8 | > 0 |
| `magnetic_5_drop_end` | 5 V 陡降末行 | 行号 | 12 | > 0 |

### 半导体 PN 结温度特性研究实验（pn-junction）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `si_current_e7` | 硅管电流 | ×10⁻⁷ A | 14 | 3–500 | 硅管四温度伏安特性 |
| `si_voltage_room_v` | 室温正向电压 | V | 14 | 3–500 | 硅管四温度伏安特性 |
| `si_voltage_30_v` | 30℃组正向电压 | V | 14 | 3–500 | 硅管四温度伏安特性 |
| `si_voltage_50_v` | 50℃组正向电压 | V | 14 | 3–500 | 硅管四温度伏安特性 |
| `si_voltage_80_v` | 80℃组正向电压 | V | 14 | 3–500 | 硅管四温度伏安特性 |
| `si_temperature_c` | 恒流降温实测温度 | ℃ | 9 | 3–60 | 硅管恒流温度特性 |
| `si_temperature_voltage_v` | 正向电压 | V | 9 | 3–60 | 硅管恒流温度特性 |
| `duty_time_min` | 从接通起时间 | min | 11 | 11–11 | LED占空比与直流对比 |
| `duty_1000_v` | 1:1000 正向电压 | V | 11 | 11–11 | LED占空比与直流对比 |
| `duty_1000_c` | 1:1000 表面温度 | ℃ | 11 | 11–11 | LED占空比与直流对比 |
| `duty_100_v` | 1:100 正向电压 | V | 11 | 11–11 | LED占空比与直流对比 |
| `duty_100_c` | 1:100 表面温度 | ℃ | 11 | 11–11 | LED占空比与直流对比 |
| `duty_50_v` | 1:50 正向电压 | V | 11 | 11–11 | LED占空比与直流对比 |
| `duty_50_c` | 1:50 表面温度 | ℃ | 11 | 11–11 | LED占空比与直流对比 |
| `duty_dc_v` | 直流 正向电压 | V | 11 | 11–11 | LED占空比与直流对比 |
| `duty_dc_c` | 直流 表面温度 | ℃ | 11 | 11–11 | LED占空比与直流对比 |
| `led_temperature_c` | 热平衡实测标定温度 | ℃ | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_5_mv` | 5 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_10_mv` | 10 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_30_mv` | 30 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_60_mv` | 60 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_100_mv` | 100 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_150_mv` | 150 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_200_mv` | 200 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_250_mv` | 250 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led_300_mv` | 300 mA 的正向电压 | mV | 10 | 4–30 | LED温度—电流标定矩阵 |
| `led15_temperature_c` | 实测温度 | ℃ | 0 | 0–30 | 记录表6的15mA选测 |
| `led15_mv` | 15mA正向电压 | mV | 0 | 0–30 | 记录表6的15mA选测 |
| `light_time_s` | 从直流接通起时间 | s | 10 | 3–500 | 300mA结温与照度 |
| `light_voltage_v` | 实际正向电压 | V | 10 | 3–500 | 300mA结温与照度 |
| `light_lux` | 固定几何位置照度 | lx | 10 | 3–500 | 300mA结温与照度 |
| `light_surface_c` | 实际表面温度 | ℃ | 10 | 3–500 | 300mA结温与照度 |
| `thermal_voltage_v` | 稳态正向电压 | V | 1 | 1–30 | 300mA稳态热阻 |
| `thermal_reference_c` | 指定参考点稳态温度 | ℃ | 1 | 1–30 | 300mA稳态热阻 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `si_temperature_room_c` | 室温伏安组实测温度 | ℃ | 空 | 由后端校验 |
| `si_temperature_30_c` | 30℃伏安组实测温度 | ℃ | 30 | 由后端校验 |
| `si_temperature_50_c` | 50℃伏安组实测温度 | ℃ | 50 | 由后端校验 |
| `si_temperature_80_c` | 80℃伏安组实测温度 | ℃ | 80 | 由后端校验 |
| `si_ideality` | 硅管品质因子 n（模型假设） |  | 1 | > 0 |
| `si_constant_ua` | 硅管降温组恒定驱动电流 | μA | 100 | > 0 |
| `led_model` | 300mA测温模型：1线性，2二次（须核对残差） | 编码 | 1 | > 0 |
| `pulse_width_us` | 实际窄脉冲宽度（核对设备，非周期） | μs | 空 | > 0 |
| `heat_fraction` | 电功率转热比例（讲义近似） |  | 0.85 | > 0 |

### 热电效应研究实验（thermoelectric-effect）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `base_constantan_hot_c` | 高温端温度 | ℃ | 3 | 1–60 | 康铜：相对塞贝克系数 |
| `base_constantan_cold_c` | 低温端温度 | ℃ | 3 | 1–60 | 康铜：相对塞贝克系数 |
| `base_constantan_voltage_uv` | 相同电极极性的温差电势 | μV | 3 | 1–60 | 康铜：相对塞贝克系数 |
| `base_constantan_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 3 | 1–60 | 康铜：相对塞贝克系数 |
| `base_nichrome_hot_c` | 高温端温度 | ℃ | 3 | 1–60 | 镍铬：相对塞贝克系数 |
| `base_nichrome_cold_c` | 低温端温度 | ℃ | 3 | 1–60 | 镍铬：相对塞贝克系数 |
| `base_nichrome_voltage_uv` | 相同电极极性的温差电势 | μV | 3 | 1–60 | 镍铬：相对塞贝克系数 |
| `base_nichrome_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 3 | 1–60 | 镍铬：相对塞贝克系数 |
| `base_n_hot_c` | 高温端温度 | ℃ | 3 | 1–60 | N型半导体：相对塞贝克系数 |
| `base_n_cold_c` | 低温端温度 | ℃ | 3 | 1–60 | N型半导体：相对塞贝克系数 |
| `base_n_voltage_uv` | 相同电极极性的温差电势 | μV | 3 | 1–60 | N型半导体：相对塞贝克系数 |
| `base_n_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 3 | 1–60 | N型半导体：相对塞贝克系数 |
| `base_p_hot_c` | 高温端温度 | ℃ | 3 | 1–60 | P型半导体：相对塞贝克系数 |
| `base_p_cold_c` | 低温端温度 | ℃ | 3 | 1–60 | P型半导体：相对塞贝克系数 |
| `base_p_voltage_uv` | 相同电极极性的温差电势 | μV | 3 | 1–60 | P型半导体：相对塞贝克系数 |
| `base_p_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 3 | 1–60 | P型半导体：相对塞贝克系数 |
| `vary_constantan_hot_c` | 高温端温度 | ℃ | 5 | 1–60 | 康铜：系数随平均温度变化 |
| `vary_constantan_cold_c` | 低温端温度 | ℃ | 5 | 1–60 | 康铜：系数随平均温度变化 |
| `vary_constantan_voltage_uv` | 相同电极极性的温差电势 | μV | 5 | 1–60 | 康铜：系数随平均温度变化 |
| `vary_constantan_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 5 | 1–60 | 康铜：系数随平均温度变化 |
| `vary_nichrome_hot_c` | 高温端温度 | ℃ | 5 | 1–60 | 镍铬：系数随平均温度变化 |
| `vary_nichrome_cold_c` | 低温端温度 | ℃ | 5 | 1–60 | 镍铬：系数随平均温度变化 |
| `vary_nichrome_voltage_uv` | 相同电极极性的温差电势 | μV | 5 | 1–60 | 镍铬：系数随平均温度变化 |
| `vary_nichrome_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 5 | 1–60 | 镍铬：系数随平均温度变化 |
| `vary_n_hot_c` | 高温端温度 | ℃ | 5 | 1–60 | N型半导体：系数随平均温度变化 |
| `vary_n_cold_c` | 低温端温度 | ℃ | 5 | 1–60 | N型半导体：系数随平均温度变化 |
| `vary_n_voltage_uv` | 相同电极极性的温差电势 | μV | 5 | 1–60 | N型半导体：系数随平均温度变化 |
| `vary_n_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 5 | 1–60 | N型半导体：系数随平均温度变化 |
| `vary_p_hot_c` | 高温端温度 | ℃ | 5 | 1–60 | P型半导体：系数随平均温度变化 |
| `vary_p_cold_c` | 低温端温度 | ℃ | 5 | 1–60 | P型半导体：系数随平均温度变化 |
| `vary_p_voltage_uv` | 相同电极极性的温差电势 | μV | 5 | 1–60 | P型半导体：系数随平均温度变化 |
| `vary_p_reference` | 该温度的参考塞贝克系数（自填来源） | μV/K | 5 | 1–60 | P型半导体：系数随平均温度变化 |
| `law_homogeneous_hot_c` | 高温端温度 | ℃ | 1 | 1–60 | 均质导体定律 |
| `law_homogeneous_cold_c` | 低温端温度 | ℃ | 1 | 1–60 | 均质导体定律 |
| `law_homogeneous_ab_uv` | UAB | μV | 1 | 1–60 | 均质导体定律 |
| `law_homogeneous_ac_uv` | UAC | μV | 1 | 1–60 | 均质导体定律 |
| `law_conductor_hot_c` | 高温端温度 | ℃ | 1 | 1–60 | 中间导体定律 |
| `law_conductor_cold_c` | 低温端温度 | ℃ | 1 | 1–60 | 中间导体定律 |
| `law_conductor_ab_uv` | UAB | μV | 1 | 1–60 | 中间导体定律 |
| `law_conductor_ac_uv` | UAC | μV | 1 | 1–60 | 中间导体定律 |
| `law_electrode_hot_c` | 高温端温度 | ℃ | 1 | 1–60 | 参考电极定律 |
| `law_electrode_cold_c` | 低温端温度 | ℃ | 1 | 1–60 | 参考电极定律 |
| `law_electrode_ab_uv` | UAB | μV | 1 | 1–60 | 参考电极定律 |
| `law_electrode_ac_uv` | UAC | μV | 1 | 1–60 | 参考电极定律 |
| `law_electrode_bc_uv` | UBC | μV | 1 | 1–60 | 参考电极定律 |
| `law_temperature_t0_c` | T0 | ℃ | 1 | 1–60 | 中间温度定律 |
| `law_temperature_t1_c` | T1 | ℃ | 1 | 1–60 | 中间温度定律 |
| `law_temperature_t2_c` | T2 | ℃ | 1 | 1–60 | 中间温度定律 |
| `law_temperature_e10_uv` | E10 | μV | 1 | 1–60 | 中间温度定律 |
| `law_temperature_e20_uv` | E20 | μV | 1 | 1–60 | 中间温度定律 |
| `law_temperature_e21_uv` | E21 | μV | 1 | 1–60 | 中间温度定律 |
| `open_heater_v` | 加热器输入电压 | V | 30 | 3–100 | TEG开路电压与加热功率 |
| `open_heater_a` | 加热器输入电流 | A | 30 | 3–100 | TEG开路电压与加热功率 |
| `open_voltage_v` | TEG开路电压 | V | 30 | 3–100 | TEG开路电压与加热功率 |
| `load_input_w` | 加热器实际输入功率 Ph | W | 12 | 3–100 | TEG输出伏安与内阻 |
| `load_voltage_v` | 输出电压 UL | V | 12 | 3–100 | TEG输出伏安与内阻 |
| `load_current_a` | 输出电流 IL | A | 12 | 3–100 | TEG输出伏安与内阻 |
| `load_resistance_ohm` | 实际负载阻值 | Ω | 12 | 3–100 | TEG输出伏安与内阻 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `load_heater_voltage_v` | 负载扫描时加热器设定输入电压 | V | 30 | > 0 |

### 热辐射与红外扫描成像研究实验（thermal-radiation）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `radiation_temperature_k` | 表面实测绝对温度 | K | 7 | 3–60 | 三种表面随温度变化 |
| `temperature_black_v` | 黑面传感器输出 | V | 7 | 3–60 | 三种表面随温度变化 |
| `temperature_smooth_v` | 光滑面传感器输出 | V | 7 | 3–60 | 三种表面随温度变化 |
| `temperature_rough_v` | 粗糙面传感器输出 | V | 7 | 3–60 | 三种表面随温度变化 |
| `rail_position_m` | 导轨位置示数 | m | 7 | 3–60 | 三种表面距离传播 |
| `distance_black_v` | 黑面传感器输出 | V | 7 | 3–60 | 三种表面距离传播 |
| `distance_smooth_v` | 光滑面传感器输出 | V | 7 | 3–60 | 三种表面距离传播 |
| `distance_rough_v` | 粗糙面传感器输出 | V | 7 | 3–60 | 三种表面距离传播 |
| `scan_x_mm` | 横向实际坐标 | mm | 0 | 0–500 | 红外扫描原始点（选测） |
| `scan_y_mm` | 纵向实际坐标 | mm | 0 | 0–500 | 红外扫描原始点（选测） |
| `scan_voltage_v` | 传感器原始输出 | V | 0 | 0–500 | 红外扫描原始点（选测） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `temperature_distance_m` | 温度扫描时探测器与辐射体的固定距离 | m | 空 | > 0 |
| `rail_zero_m` | 探头贴近辐射体时的导轨零点示数 | m | 空 | 由后端校验 |
| `distance_temperature_c` | 距离扫描时实际稳定表面温度 | ℃ | 80 | 由后端校验 |
| `scan_temperature_c` | 热成像样品实际设置温度（未做填0） | ℃ | 0 | 由后端校验 |

### 薄膜电导率测量实验（film-conductivity）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `sample_id` | 样品编号 | 整数 | 3 | 3–30 | 样品与实际修正系数 |
| `material_code` | 材料编码1硅2铜3其他 | 编码 | 3 | 3–30 | 样品与实际修正系数 |
| `sample_size_mm` | 尺寸（圆片直径或比较边长，形状位置另记） | mm | 3 | 3–30 | 样品与实际修正系数 |
| `method_code` | 方法1体2有限厚度3薄片近似 | 编码 | 3 | 3–30 | 样品与实际修正系数 |
| `probe_spacing_mm` | 平均等距探针间距S | mm | 3 | 3–30 | 样品与实际修正系数 |
| `thickness_um` | 厚度W（半无限体可填0） | μm | 3 | 3–30 | 样品与实际修正系数 |
| `probe_c_cm` | 探头实际标定C（方法3未使用可填0） | cm | 3 | 3–30 | 样品与实际修正系数 |
| `thickness_g` | 查表厚度修正G（方法1/3填1） |  | 3 | 3–30 | 样品与实际修正系数 |
| `shape_d` | 形状/测量位置修正D（半无限体填1） |  | 3 | 3–30 | 样品与实际修正系数 |
| `iv_sample_id` | 对应样品编号 | 整数 | 24 | 24–1000 | 四探针原始伏安记录 |
| `iv_current_ma` | 外探针电流 | mA | 24 | 24–1000 | 四探针原始伏安记录 |
| `iv_voltage_mv` | 内探针电压 | mV | 24 | 24–1000 | 四探针原始伏安记录 |
| `uniform_x_mm` | 五点相对样品中心横坐标 | mm | 5 | 5–5 | 大硅片五点均匀性 |
| `uniform_y_mm` | 五点相对样品中心纵坐标 | mm | 5 | 5–5 | 大硅片五点均匀性 |
| `uniform_current_ma` | 五点外探针电流 | mA | 5 | 5–5 | 大硅片五点均匀性 |
| `uniform_voltage_mv` | 五点内探针电压 | mV | 5 | 5–5 | 大硅片五点均匀性 |
| `insulator_kind` | 1体电流2表面电流 | 编码 | 20 | 12–1000 | 绝缘体伏安与温度特性 |
| `insulator_temperature_c` | 实际稳定温度 | ℃ | 20 | 12–1000 | 绝缘体伏安与温度特性 |
| `insulator_voltage_v` | 实际施加电压 | V | 20 | 12–1000 | 绝缘体伏安与温度特性 |
| `insulator_current_pa` | 实际电流（正向接线） | pA | 20 | 12–1000 | 绝缘体伏安与温度特性 |
| `meter_kind` | 1体电阻2表面电阻 | 编码 | 0 | 0–1000 | 高阻计表盘换算（选测） |
| `meter_temperature_c` | 实际温度 | ℃ | 0 | 0–1000 | 高阻计表盘换算（选测） |
| `meter_voltage_v` | 测试电压档10/100/250/500/1000 | V | 0 | 0–1000 | 高阻计表盘换算（选测） |
| `meter_reading_mohm` | 原表盘兆欧读数 | MΩ | 0 | 0–1000 | 高阻计表盘换算（选测） |
| `meter_multiplier` | 倍率开关值 | 倍 | 0 | 0–1000 | 高阻计表盘换算（选测） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `uniform_sample_id` | 用于五点均匀性的大硅片样品编号 | 整数 | 空 | > 0 |
| `electrode_diameter_cm` | 绝缘体保护电极直径D | cm | 空 | > 0 |
| `electrode_gap_cm` | 环电极与保护电极间距g | cm | 0.2 | > 0 |
| `insulator_thickness_um` | 绝缘体/氧化铝膜厚度t | μm | 空 | > 0 |
| `electrode_b` | 有效面积系数B（薄膜取0，块材按g/t查表） |  | 0 | ≥ 0 |

### 传感器特性综合实验（sensor-characteristics）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `bridge_mass_g` | 砝码质量（不含已调零托盘） | g | 9 | 3–100 | 三种应变桥加减载 |
| `single_up_v` | 单桥加砝码电压 | V | 9 | 3–100 | 三种应变桥加减载 |
| `single_down_v` | 单桥减砝码电压（按同质量对应） | V | 9 | 3–100 | 三种应变桥加减载 |
| `half_up_v` | 半桥加砝码电压 | V | 9 | 3–100 | 三种应变桥加减载 |
| `half_down_v` | 半桥减砝码电压（按同质量对应） | V | 9 | 3–100 | 三种应变桥加减载 |
| `full_up_v` | 全桥加砝码电压 | V | 9 | 3–100 | 三种应变桥加减载 |
| `full_down_v` | 全桥减砝码电压（按同质量对应） | V | 9 | 3–100 | 三种应变桥加减载 |
| `left_x_mm` | 左移实际位移 | mm | 11 | 3–100 | left电容位移 |
| `left_u_v` | 原始输出电压 | V | 11 | 3–100 | left电容位移 |
| `right_x_mm` | 右移实际位移 | mm | 11 | 3–100 | right电容位移 |
| `right_u_v` | 原始输出电压 | V | 11 | 3–100 | right电容位移 |
| `rtd_temperature_c` | RTD实际温度 | ℃ | 17 | 3–100 | RTD温度记录 |
| `rtd_output` | 电阻 | Ω | 17 | 3–100 | RTD温度记录 |
| `ptc_temperature_c` | PTC实际温度 | ℃ | 17 | 3–100 | PTC温度记录 |
| `ptc_output` | 电阻 | Ω | 17 | 3–100 | PTC温度记录 |
| `ptc_fit` | 选为线性段1/不选0 | 编码 | 17 | 3–100 | PTC温度记录 |
| `ntc_temperature_c` | NTC实际温度 | ℃ | 17 | 3–100 | NTC温度记录 |
| `ntc_output` | 电阻 | Ω | 17 | 3–100 | NTC温度记录 |
| `ntc_fit` | 选为线性段1/不选0 | 编码 | 17 | 3–100 | NTC温度记录 |
| `diode_temperature_c` | PN结（恒流1mA）实际温度 | ℃ | 17 | 3–100 | PN结（恒流1mA）温度记录 |
| `diode_output` | 原始电压 | V | 17 | 3–100 | PN结（恒流1mA）温度记录 |
| `lm35_temperature_c` | LM35（仅大于0℃）实际温度 | ℃ | 14 | 3–100 | LM35（仅大于0℃）温度记录 |
| `lm35_output` | 原始电压 | mV | 14 | 3–100 | LM35（仅大于0℃）温度记录 |
| `ad590_temperature_c` | AD590实际温度 | ℃ | 17 | 3–100 | AD590温度记录 |
| `ad590_output` | 串联电阻压降 | V | 17 | 3–100 | AD590温度记录 |
| `couple_temperature_c` | 热电偶实际温度 | ℃ | 17 | 3–100 | 热电偶温度记录 |
| `couple_output` | 放大后电压 | mV | 17 | 3–100 | 热电偶温度记录 |
| `pile_temperature_c` | 红外热电堆实际温度 | ℃ | 17 | 3–100 | 红外热电堆温度记录 |
| `pile_output` | 放大后电压 | mV | 17 | 3–100 | 红外热电堆温度记录 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `single_fullscale_v` | 单桥实际满量程输出跨度A | V | 空 | > 0 |
| `half_fullscale_v` | 半桥实际满量程输出跨度A | V | 空 | > 0 |
| `full_fullscale_v` | 全桥实际满量程输出跨度A | V | 空 | > 0 |
| `ad590_resistance_ohm` | AD590实际串联电阻 | Ω | 10000 | > 0 |
| `couple_reference_c` | 热电偶冷端实测温度 | ℃ | 空 | 由后端校验 |
| `couple_gain` | 热电偶实际电压增益 | 倍 | 100 | > 0 |
| `pile_gain` | 热电堆实际电压增益 | 倍 | 100 | > 0 |
| `pile_reference_ohm` | 红外热电堆参考端NTC实测电阻 | Ω | 空 | > 0 |
| `pile_r25_ohm` | 参考端NTC在25℃标称电阻 | Ω | 10000 | > 0 |
| `pile_beta_k` | 参考端NTC材料常数β | K | 3970 | > 0 |

### 交流电路的谐振现象与介电常数（ac-resonance）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `series_frequency_hz` | 实际扫频频率 | Hz | 21 | 5–100 | 串联电阻电压 |
| `series_voltage_v` | 实测电压（统一幅值定义） | V | 21 | 5–100 | 串联电阻电压 |
| `parallel_frequency_hz` | 实际扫频频率 | Hz | 21 | 5–100 | 并联两端电压 |
| `parallel_voltage_v` | 实测电压（统一幅值定义） | V | 21 | 5–100 | 并联两端电压 |
| `contact_mm` | 极板刚电接触千分尺示数 | mm | 6 | 6–6 | 零位测量 |
| `air_position_mm` | 空气组千分尺示数 | mm | 6 | 6–6 | 串联介电常数 |
| `air_frequency_hz` | 对应串联谐振频率 | Hz | 6 | 6–6 | 串联介电常数 |
| `parallel_air_position_mm` | 千分尺示数 | mm | 0 | 0–100 | 并联介电常数选测 |
| `parallel_air_frequency_hz` | 对应并联谐振频率 | Hz | 0 | 0–100 | 并联介电常数选测 |
| `pmma_thickness_mm` | 厚度 | mm | 6 | 6–6 | 有机玻璃几何测量 |
| `pmma_diameter_mm` | 直径 | mm | 6 | 6–6 | 有机玻璃几何测量 |
| `ptfe_thickness_mm` | 厚度 | mm | 6 | 6–6 | 聚四氟乙烯几何测量 |
| `ptfe_diameter_mm` | 直径 | mm | 6 | 6–6 | 聚四氟乙烯几何测量 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `series_r_ohm` | 串联电阻R | Ω | 空 | > 0 |
| `series_l_mh` | 串联电感L | mH | 空 | > 0 |
| `series_c_uf` | 串联电容C | μF | 空 | > 0 |
| `series_f0_hz` | 串联实测谐振频率 | Hz | 空 | > 0 |
| `series_f1_hz` | 串联实测低侧半功率频率 | Hz | 空 | > 0 |
| `series_f2_hz` | 串联实测高侧半功率频率 | Hz | 空 | > 0 |
| `parallel_r_ohm` | 并联外接电阻R | Ω | 空 | > 0 |
| `parallel_l_mh` | 并联电感L | mH | 空 | > 0 |
| `parallel_c_uf` | 并联电容C | μF | 空 | > 0 |
| `parallel_f0_hz` | 并联实测谐振频率 | Hz | 空 | > 0 |
| `parallel_f1_hz` | 并联实测低侧半功率频率 | Hz | 空 | > 0 |
| `parallel_f2_hz` | 并联实测高侧半功率频率 | Hz | 空 | > 0 |
| `series_total_v` | 串联谐振总电压 | V | 空 | > 0 |
| `series_ur_v` | 串联谐振电阻电压 | V | 空 | > 0 |
| `series_ul_v` | 串联谐振电感电压 | V | 空 | > 0 |
| `series_uc_v` | 串联谐振电容电压 | V | 空 | > 0 |
| `parallel_loss_ohm` | 并联电感实测损耗电阻 | Ω | 空 | > 0 |
| `zero_correction_mm` | 极板零位校准值d0 | mm | 0.010 | 由后端校验 |
| `plate_diameter_mm` | 极板实际直径 | mm | 50.0 | > 0 |
| `dielectric_l_mh` | 介电仪实际电感 | mH | 空 | > 0 |
| `pmma_y1_mm` | 有机玻璃未放介质时示数Y1 | mm | 空 | 由后端校验 |
| `pmma_y2_mm` | 有机玻璃同频恢复谐振后示数Y2 | mm | 空 | 由后端校验 |
| `pmma_fixed_frequency_hz` | 有机玻璃保持不变的谐振频率Hz | Hz | 空 | > 0 |
| `ptfe_y1_mm` | 聚四氟乙烯未放介质时示数Y1 | mm | 空 | 由后端校验 |
| `ptfe_y2_mm` | 聚四氟乙烯同频恢复谐振后示数Y2 | mm | 空 | 由后端校验 |
| `ptfe_fixed_frequency_hz` | 聚四氟乙烯保持不变的谐振频率Hz | Hz | 空 | > 0 |

### 微弱信号检测与锁相放大器（weak-signal）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `signal_input_mv` | 待测正弦波已衰减实际值 | mVrms | 5 | 5–200 | 强噪声提取 |
| `signal_noise_mv` | 叠加噪声有效值 | mVrms | 5 | 5–200 | 强噪声提取 |
| `signal_lockin_mv` | 锁相测得R | mVrms | 5 | 5–200 | 强噪声提取 |
| `signal_phase_deg` | 锁相测得相位θ | ° | 5 | 5–200 | 强噪声提取 |
| `signal_scope_mv` | 示波器实测有效值 | mVrms | 5 | 5–200 | 强噪声提取 |
| `harmonic_order` | 谐波奇数阶n | 整数 | 7 | 7–200 | 方波谐波 |
| `harmonic_r_uv` | 实测谐波R（原表测量列mV需先乘1000） | μVrms | 7 | 7–200 | 方波谐波 |
| `manual_r_frequency_hz` | 测量频率 | Hz | 10 | 3–200 | 四线手动电阻 |
| `manual_r_dut_x_mv` | 被测件X | mV | 10 | 3–200 | 四线手动电阻 |
| `manual_r_dut_y_mv` | 被测件Y | mV | 10 | 3–200 | 四线手动电阻 |
| `manual_r_standard_x_mv` | 标准电阻X | mV | 10 | 3–200 | 四线手动电阻 |
| `manual_r_standard_y_mv` | 标准电阻Y | mV | 10 | 3–200 | 四线手动电阻 |
| `manual_c_frequency_hz` | 测量频率 | Hz | 10 | 3–200 | 四线手动电容 |
| `manual_c_dut_x_mv` | 被测件X | mV | 10 | 3–200 | 四线手动电容 |
| `manual_c_dut_y_mv` | 被测件Y | mV | 10 | 3–200 | 四线手动电容 |
| `manual_c_standard_x_mv` | 标准电阻X | mV | 10 | 3–200 | 四线手动电容 |
| `manual_c_standard_y_mv` | 标准电阻Y | mV | 10 | 3–200 | 四线手动电容 |
| `auto_r_frequency_hz` | 测量频率 | Hz | 10 | 3–200 | 四线自动电阻 |
| `auto_r_real_ohm` | 程序实际实部 | Ω | 10 | 3–200 | 四线自动电阻 |
| `auto_r_imag_ohm` | 程序实际虚部（保留符号） | Ω | 10 | 3–200 | 四线自动电阻 |
| `auto_c_frequency_hz` | 测量频率 | Hz | 10 | 3–200 | 四线自动电容 |
| `auto_c_real_ohm` | 程序实际实部 | Ω | 10 | 3–200 | 四线自动电容 |
| `auto_c_imag_ohm` | 程序实际虚部（保留符号） | Ω | 10 | 3–200 | 四线自动电容 |
| `varactor_bias_v` | 反向偏置电压幅值（零及正） | V | 10 | 3–200 | 变容二极管 |
| `varactor_r_mv` | 实测R | mVrms | 10 | 3–200 | 变容二极管 |
| `noise_50_x_nv` | 50Ω电阻X原始采样（不是Noise谱密度读数） | nV | 1001 | 1001–20000 | 50Ω噪声采样 |
| `noise_1k_x_nv` | 1kΩ电阻X原始采样（不是Noise谱密度读数） | nV | 1001 | 1001–20000 | 1kΩ噪声采样 |
| `noise_10k_x_nv` | 10kΩ电阻X原始采样（不是Noise谱密度读数） | nV | 1001 | 1001–20000 | 10kΩ噪声采样 |
| `noise_100k_x_nv` | 100kΩ电阻X原始采样（不是Noise谱密度读数） | nV | 1001 | 1001–20000 | 100kΩ噪声采样 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `signal_frequency_hz` | 强噪声实验实际频率 | Hz | 1000 | > 0 |
| `signal_tc_s` | 强噪声实验时间常数 | s | 1 | > 0 |
| `signal_slope_db` | 强噪声低通陡降6/12/18/24 | dB/oct | 24 | > 0 |
| `ttl_vpp_v` | 谐波实验实际TTL峰峰值 | Vpp | 5 | > 0 |
| `attenuation_db` | 方波实际电压衰减（正dB） | dB | 80 | ≥ 0 |
| `standard_r_ohm` | 四线标准电阻Rs | Ω | 10 | > 0 |
| `reference_r_ohm` | 待测电阻参考值 | Ω | 空 | > 0 |
| `reference_c_nf` | 待测电容参考值 | nF | 空 | > 0 |
| `varactor_input_mv` | 变容二极管激励有效值 | mVrms | 10 | > 0 |
| `varactor_c0_nf` | 变容测量标准电容C0 | nF | 6.8 | > 0 |
| `varactor_frequency_hz` | 变容测量实际频率 | Hz | 10000 | > 0 |
| `noise_temperature_k` | 热噪声实测绝对温度 | K | 空 | > 0 |
| `noise_tc_s` | 噪声时间常数 | s | 1 | > 0 |
| `noise_slope_db` | 噪声低通陡降6/12/18/24 | dB/oct | 24 | > 0 |
| `noise_sample_interval_s` | 各组实际等间隔采样间隔 | s | 0.05 | > 0 |

### 金刚石NV色心量子计算实验（nv-center）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `cw_frequency_mhz` | 实际扫描频率 | MHz | 51 | 5–1000 | 连续波 |
| `cw_signal_mv` | 实际荧光探测电压 | mV | 51 | 5–1000 | 连续波 |
| `mw1_rabi_time_ns` | 实际脉冲持续时间 | ns | 51 | 5–1000 | MW1拉比曲线 |
| `mw1_rabi_signal_mv` | 实际信号 | mV | 51 | 5–1000 | MW1拉比曲线 |
| `mw1_peak_order` | 同相极值整数周期编号（允许跨周期） | 整数 | 4 | 3–30 | MW1拉比周期标记 |
| `mw1_peak_time_ns` | 对应同相极值实际时刻 | ns | 4 | 3–30 | MW1拉比周期标记 |
| `mw1_echo_time_ns` | 扫描演化时间（按实际导出轴） | ns | 31 | 5–1000 | MW1回波曲线 |
| `mw1_echo_signal_mv` | 实际回波信号 | mV | 31 | 5–1000 | MW1回波曲线 |
| `mw2_rabi_time_ns` | 实际脉冲持续时间 | ns | 51 | 5–1000 | MW2拉比曲线 |
| `mw2_rabi_signal_mv` | 实际信号 | mV | 51 | 5–1000 | MW2拉比曲线 |
| `mw2_peak_order` | 同相极值整数周期编号（允许跨周期） | 整数 | 4 | 3–30 | MW2拉比周期标记 |
| `mw2_peak_time_ns` | 对应同相极值实际时刻 | ns | 4 | 3–30 | MW2拉比周期标记 |
| `mw2_echo_time_ns` | 扫描演化时间（按实际导出轴） | ns | 31 | 5–1000 | MW2回波曲线 |
| `mw2_echo_signal_mv` | 实际回波信号 | mV | 31 | 5–1000 | MW2回波曲线 |
| `dj1_time_ns` | 实际输出时间 | ns | 31 | 5–1000 | DJ1回波 |
| `dj1_signal_mv` | 实际探测输出 | mV | 31 | 5–1000 | DJ1回波 |
| `dj2_time_ns` | 实际输出时间 | ns | 31 | 5–1000 | DJ2回波 |
| `dj2_signal_mv` | 实际探测输出 | mV | 31 | 5–1000 | DJ2回波 |
| `dj3_time_ns` | 实际输出时间 | ns | 31 | 5–1000 | DJ3回波 |
| `dj3_signal_mv` | 实际探测输出 | mV | 31 | 5–1000 | DJ3回波 |
| `dj4_time_ns` | 实际输出时间 | ns | 31 | 5–1000 | DJ4回波 |
| `dj4_signal_mv` | 实际探测输出 | mV | 31 | 5–1000 | DJ4回波 |
| `power_dbm` | 同源实测微波功率 | dBm | 0 | 0–50 | 拉比频率功率拓展（选测） |
| `power_period_ns` | 实测拉比周期 | ns | 0 | 0–50 | 拉比频率功率拓展（选测） |
| `t2_total_time_ns` | 完整自由演化总时间t（非单臂τ） | ns | 0 | 0–1000 | T2拓展（选测） |
| `t2_signal_mv` | 实际回波包络信号 | mV | 0 | 0–1000 | T2拓展（选测） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `cw_minus_mhz` | CW低频局部谷共振频率 | MHz | 空 | > 0 |
| `cw_plus_mhz` | CW高频局部谷共振频率 | MHz | 空 | > 0 |
| `cw_power_dbm` | CW实际功率 | dBm | 空 | 由后端校验 |
| `cw_cycles` | CW实际循环次数 | 次 | 空 | > 0 |
| `mw1_rabi_power_dbm` | MW1拉比实际功率 | dBm | 空 | 由后端校验 |
| `mw1_rabi_cycles` | MW1拉比累加次数 | 次 | 空 | 由后端校验 |
| `mw1_echo_power_dbm` | MW1回波实际功率 | dBm | 空 | 由后端校验 |
| `mw1_echo_cycles` | MW1回波累加次数 | 次 | 空 | 由后端校验 |
| `mw1_echo_half_ns` | MW1回波实际π/2脉冲宽度 | ns | 空 | 由后端校验 |
| `mw1_echo_pi_ns` | MW1回波实际π脉冲宽度 | ns | 空 | 由后端校验 |
| `mw1_echo_baseline_mv` | MW1回波实际基线 | mV | 空 | 由后端校验 |
| `mw2_rabi_power_dbm` | MW2拉比实际功率 | dBm | 空 | 由后端校验 |
| `mw2_rabi_cycles` | MW2拉比累加次数 | 次 | 空 | 由后端校验 |
| `mw2_echo_power_dbm` | MW2回波实际功率 | dBm | 空 | 由后端校验 |
| `mw2_echo_cycles` | MW2回波累加次数 | 次 | 空 | 由后端校验 |
| `mw2_echo_half_ns` | MW2回波实际π/2脉冲宽度 | ns | 空 | 由后端校验 |
| `mw2_echo_pi_ns` | MW2回波实际π脉冲宽度 | ns | 空 | 由后端校验 |
| `mw2_echo_baseline_mv` | MW2回波实际基线 | mV | 空 | 由后端校验 |
| `dj_window_start_ns` | DJ共同回波判别窗起点 | ns | 空 | 由后端校验 |
| `dj_window_end_ns` | DJ共同回波判别窗终点 | ns | 空 | 由后端校验 |
| `dj_threshold_mv` | DJ实测噪声判别阈值幅度 | mV | 空 | 由后端校验 |
| `dj_mw1_power_dbm` | DJ实际MW1功率 | dBm | 空 | 由后端校验 |
| `dj_mw2_power_dbm` | DJ实际MW2功率 | dBm | 空 | 由后端校验 |
| `dj_cycles` | DJ实际累加次数 | 次 | 空 | 由后端校验 |
| `dj1_baseline_mv` | DJ1实际基线 | mV | 空 | 由后端校验 |
| `dj2_baseline_mv` | DJ2实际基线 | mV | 空 | 由后端校验 |
| `dj3_baseline_mv` | DJ3实际基线 | mV | 空 | 由后端校验 |
| `dj4_baseline_mv` | DJ4实际基线 | mV | 空 | 由后端校验 |

### 钠原子光谱测量与观察（sodium-spectrum）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `calibration_raw_nm` | 两个实测校准峰原始波长 | nm | 2 | 2–2 | 两点波长校准 |
| `calibration_reference_nm` | 对应实际采用参考波长（注明来源） | nm | 2 | 2–2 | 两点波长校准 |
| `doublet_id` | 双线组编号 | 整数 | 7 | 3–100 | 钠双重结构 |
| `series_code` | 1主线P→3S2锐线S→3P3漫线D→3P | 编码 | 7 | 3–100 | 钠双重结构 |
| `upper_n` | 上能级主量子数n | 整数 | 7 | 3–100 | 钠双重结构 |
| `short_raw_nm` | 短波峰原始波长 | nm | 7 | 3–100 | 钠双重结构 |
| `long_raw_nm` | 长波峰原始波长（漫线合并峰） | nm | 7 | 3–100 | 钠双重结构 |
| `short_signal` | 短波峰实测信号 | 统一单位 | 7 | 3–100 | 钠双重结构 |
| `long_signal` | 长波峰实测信号 | 统一单位 | 7 | 3–100 | 钠双重结构 |
| `short_background` | 短波峰实际背景 | 统一单位 | 7 | 3–100 | 钠双重结构 |
| `long_background` | 长波峰实际背景 | 统一单位 | 7 | 3–100 | 钠双重结构 |
| `defect_lower_id` | 较低n双线组编号 | 整数 | 3 | 1–100 | 量子亏损查表插值 |
| `defect_upper_id` | 同线系相邻n+1组编号 | 整数 | 3 | 1–100 | 量子亏损查表插值 |
| `defect_m` | 所查表的有效量子数整数部分m | 整数 | 3 | 1–100 | 量子亏损查表插值 |
| `defect_a_low` | 表内较小a节点 |  | 3 | 1–100 | 量子亏损查表插值 |
| `defect_a_high` | 表内较大a节点 |  | 3 | 1–100 | 量子亏损查表插值 |
| `slit_scan_id` | 扫描组编号 | 整数 | 0 | 0–5000 | 狭缝影响原始扫描（选测） |
| `slit_width_mm` | 该组实际入射狭缝宽度 | mm | 0 | 0–5000 | 狭缝影响原始扫描（选测） |
| `slit_wavelength_nm` | 原始扫描波长 | nm | 0 | 0–5000 | 狭缝影响原始扫描（选测） |
| `slit_signal` | 实际扫描信号 | 统一单位 | 0 | 0–5000 | 狭缝影响原始扫描（选测） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `rydberg_cm` | 查表采用里德伯常数 | 1/cm | 109737.31 | > 0 |
| `pmt_voltage_v` | 光电倍增管实际电压 | V | 空 | ≥ 0 |
| `intensity_mode` | 统一强度定义1峰高2积分面积（不得混用） | 编码 | 1 | > 0 |

### 桥梁振动测量实验（bridge-vibration）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `static_structure` | 基本结构编号1–6 | 编码 | 16 | 2–1000 | 基本结构静力三次测量 |
| `static_member` | 实际杆件编号 | 整数 | 16 | 2–1000 | 基本结构静力三次测量 |
| `static_mass_kg` | 实际挂载总质量 | kg | 16 | 2–1000 | 基本结构静力三次测量 |
| `static_range_n` | 该通道实际量程 | N | 16 | 2–1000 | 基本结构静力三次测量 |
| `static_force_1_n` | 第一次有符号读数 | N | 16 | 2–1000 | 基本结构静力三次测量 |
| `static_force_2_n` | 第二次有符号读数 | N | 16 | 2–1000 | 基本结构静力三次测量 |
| `static_force_3_n` | 第三次有符号读数 | N | 16 | 2–1000 | 基本结构静力三次测量 |
| `free_condition` | 实际复杂桥工况编号 | 整数 | 18 | 6–1000 | 复杂桥自由振动 |
| `free_mode` | 人工匹配模态编号 | 整数 | 18 | 6–1000 | 复杂桥自由振动 |
| `free_sensor` | 传感器编号1–6（6为驱动力100N） | 编码 | 18 | 6–1000 | 复杂桥自由振动 |
| `free_excitation` | 激励1对称2反对称3其他 | 编码 | 18 | 6–1000 | 复杂桥自由振动 |
| `free_mass_kg` | 附加质量（无则0） | kg | 18 | 6–1000 | 复杂桥自由振动 |
| `free_position_mm` | 附加质量位置（无则0，见实际坐标图） | mm | 18 | 6–1000 | 复杂桥自由振动 |
| `free_frequency_1_hz` | 第1次敲击FFT峰位 | Hz | 18 | 6–1000 | 复杂桥自由振动 |
| `free_frequency_2_hz` | 第2次敲击FFT峰位 | Hz | 18 | 6–1000 | 复杂桥自由振动 |
| `free_frequency_3_hz` | 第3次敲击FFT峰位 | Hz | 18 | 6–1000 | 复杂桥自由振动 |
| `forced_condition` | 对应工况编号 | 整数 | 12 | 6–1000 | 复杂桥受迫振动 |
| `forced_mode` | 对应人工匹配模态编号 | 整数 | 12 | 6–1000 | 复杂桥受迫振动 |
| `forced_sensor` | 传感器编号1–6 | 编码 | 12 | 6–1000 | 复杂桥受迫振动 |
| `forced_frequency_hz` | 实际驱动频率 | Hz | 12 | 6–1000 | 复杂桥受迫振动 |
| `forced_drive_v` | 实际信号源幅值（统一定义） | V | 12 | 6–1000 | 复杂桥受迫振动 |
| `forced_response_n` | 实际传感器力响应幅值（非位移） | N | 12 | 6–1000 | 复杂桥受迫振动 |
| `fft_scan` | FFT谱编号 | 整数 | 0 | 0–10000 | Capstone原始FFT（选测） |
| `fft_condition` | 对应工况编号 | 整数 | 0 | 0–10000 | Capstone原始FFT（选测） |
| `fft_sensor` | 对应传感器1–6 | 编码 | 0 | 0–10000 | Capstone原始FFT（选测） |
| `fft_frequency_hz` | Capstone实际导出频率 | Hz | 0 | 0–10000 | Capstone原始FFT（选测） |
| `fft_amplitude` | 原始FFT幅值（单位见附件） | 统一单位 | 0 | 0–10000 | Capstone原始FFT（选测） |
| `node_condition` | 对应工况编号 | 整数 | 0 | 0–1000 | 实际节点腹点观察（选填坐标） |
| `node_mode` | 对应模态编号 | 整数 | 0 | 0–1000 | 实际节点腹点观察（选填坐标） |
| `node_x_mm` | 实际观察位置横坐标 | mm | 0 | 0–1000 | 实际节点腹点观察（选填坐标） |
| `node_y_mm` | 实际观察位置纵坐标 | mm | 0 | 0–1000 | 实际节点腹点观察（选填坐标） |
| `node_kind` | 1节点2腹点 | 编码 | 0 | 0–1000 | 实际节点腹点观察（选填坐标） |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `sample_rate_hz` | 实际采样率 | Hz | 70 | > 0 |
| `tension_sign` | 实际标定受拉为正填1，为负填−1 | 编码 | 1 | 由后端校验 |
| `reference_condition` | 用于对比的基准工况编号 | 整数 | 1 | > 0 |

### 燃料电池综合特性实验（fuel-cell）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `electro_current_a` | 电解池实际输入电流 | A | 5 | 3–200 | 电解池与法拉第定律 |
| `electro_voltage_v` | 实际输入电压 | V | 5 | 3–200 | 电解池与法拉第定律 |
| `electro_time_s` | 对应体积变化实际时间 | s | 5 | 3–200 | 电解池与法拉第定律 |
| `electro_initial_ml` | 气塔初始氢气刻度 | mL | 5 | 3–200 | 电解池与法拉第定律 |
| `electro_final_ml` | 气塔结束氢气刻度 | mL | 5 | 3–200 | 电解池与法拉第定律 |
| `fuel_voltage_mv` | 燃料电池实际输出电压 | mV | 19 | 3–200 | 燃料电池极化 |
| `fuel_current_ma` | 实际输出电流 | mA | 19 | 3–200 | 燃料电池极化 |
| `solar_voltage_v` | 太阳能电池实际输出电压 | V | 15 | 3–200 | 太阳能电池特性 |
| `solar_current_ma` | 实际输出电流 | mA | 15 | 3–200 | 太阳能电池特性 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `gas_temperature_c` | 气体实际温度 | ℃ | 空 | 由后端校验 |
| `ambient_pressure_kpa` | 实测当地绝对大气压 | kPa | 空 | > 0 |
| `gas_head_kpa` | 实测气压减大气压的液柱压差（按讲义忽略填0） | kPa | 0 | 由后端校验 |
| `gas_vapor_kpa` | 实际水汽分压（按讲义忽略填0，不自动查表） | kPa | 0 | ≥ 0 |
| `fuel_supply_current_ma` | 测燃料电池时实际稳定电解电流 | mA | 300 | > 0 |
| `fuel_voc_mv` | 燃料电池实测开路电压 | mV | 空 | > 0 |
| `solar_voc_v` | 太阳能电池实测开路电压 | V | 空 | > 0 |
| `solar_isc_ma` | 太阳能电池实测短路电流 | mA | 空 | > 0 |

### PASCO受迫振动实验（pasco-oscillator）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `free_half_times_s` | 逐半周期同一相位交替特征时刻 | s | 10 | 10–10 | 自由振动逐差 |
| `gap6_time_s` | 实际阻尼时间 | s | 301 | 12–3000 | 约6mm阻尼波形 |
| `gap6_angle_rad` | 实际盘角位移（带符号） | rad | 301 | 12–3000 | 约6mm阻尼波形 |
| `gap6_drive_hz` | 实际驱动频率 | Hz | 51 | 5–3000 | 约6mm幅频 |
| `gap6_amplitude_rad` | 实际稳定角振幅 | rad | 51 | 5–3000 | 约6mm幅频 |
| `gap5_time_s` | 实际阻尼时间 | s | 301 | 12–3000 | 约5mm阻尼波形 |
| `gap5_angle_rad` | 实际盘角位移（带符号） | rad | 301 | 12–3000 | 约5mm阻尼波形 |
| `gap5_drive_hz` | 实际驱动频率 | Hz | 51 | 5–3000 | 约5mm幅频 |
| `gap5_amplitude_rad` | 实际稳定角振幅 | rad | 51 | 5–3000 | 约5mm幅频 |
| `gap4_time_s` | 实际阻尼时间 | s | 301 | 12–3000 | 约4mm阻尼波形 |
| `gap4_angle_rad` | 实际盘角位移（带符号） | rad | 301 | 12–3000 | 约4mm阻尼波形 |
| `gap4_drive_hz` | 实际驱动频率 | Hz | 51 | 5–3000 | 约4mm幅频 |
| `gap4_amplitude_rad` | 实际稳定角振幅 | rad | 51 | 5–3000 | 约4mm幅频 |
| `gap3_time_s` | 实际阻尼时间 | s | 301 | 12–3000 | 约3mm阻尼波形 |
| `gap3_angle_rad` | 实际盘角位移（带符号） | rad | 301 | 12–3000 | 约3mm阻尼波形 |
| `gap3_drive_hz` | 实际驱动频率 | Hz | 51 | 5–3000 | 约3mm幅频 |
| `gap3_amplitude_rad` | 实际稳定角振幅 | rad | 51 | 5–3000 | 约3mm幅频 |
| `phase_gap_code` | 对应名义磁铁距离3/4/5/6 | 编码 | 0 | 0–1000 | 相频选测 |
| `phase_frequency_hz` | 实际驱动频率 | Hz | 0 | 0–1000 | 相频选测 |
| `phase_driver_time_s` | 驱动同相位特征时刻 | s | 0 | 0–1000 | 相频选测 |
| `phase_disk_time_s` | 盘同相位特征滞后时刻 | s | 0 | 0–1000 | 相频选测 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `disk_mass_g` | 铝盘实际质量 | g | 空 | > 0 |
| `disk_diameter_mm` | 铝盘实际直径 | mm | 空 | > 0 |
| `pulley_diameter_mm` | 传感器滑轮实际直径 | mm | 空 | > 0 |
| `calibration_mass_g` | 静态挂码实际质量 | g | 20 | > 0 |
| `calibration_angle_rad` | 挂码前后实际角位移增量幅度 | rad | 空 | > 0 |
| `gravity_ms2` | 采用重力加速度 | m/s² | 9.8 | > 0 |
| `sample_rate_hz` | 实际角传感器采样率 | Hz | 50 | > 0 |
| `fit_frequency_min_hz` | 阻尼拟合频率搜索下限 | Hz | 空 | > 0 |
| `fit_frequency_max_hz` | 阻尼拟合频率搜索上限 | Hz | 空 | > 0 |
| `fit_beta_max_s` | 阻尼拟合β搜索上限 | 1/s | 空 | > 0 |
| `gap6_actual_mm` | 名义6mm的实测磁铁距离 | mm | 6 | > 0 |
| `gap5_actual_mm` | 名义5mm的实测磁铁距离 | mm | 5 | > 0 |
| `gap4_actual_mm` | 名义4mm的实测磁铁距离 | mm | 4 | > 0 |
| `gap3_actual_mm` | 名义3mm的实测磁铁距离 | mm | 3 | > 0 |

### 数字全息实验（digital-holography）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `object_segment_cm` | 物光各实际传播段长度 | cm | 4 | 1–100 | 物光路径 |
| `object_refractive_index` | 各段采用折射率（空气近似1） |  | 4 | 1–100 | 物光路径 |
| `reference_segment_cm` | 参考光各实际传播段长度 | cm | 4 | 1–100 | 参考路径 |
| `reference_refractive_index` | 各段采用折射率（空气近似1） |  | 4 | 1–100 | 参考路径 |
| `fringe_span_pixels` | 实际相邻同类条纹跨越总像素距离 | px | 0 | 0–100 | 选测条纹周期核对 |
| `fringe_period_count` | 跨越的完整条纹周期数（非条纹条数） | 整数 | 0 | 0–100 | 选测条纹周期核对 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `object_last_x_cm` | 物光最后基准点x | cm | 空 | 由后端校验 |
| `object_last_z_cm` | 物光最后基准点z（传播前，负值） | cm | 空 | 由后端校验 |
| `reference_last_x_cm` | 参考光最后基准点x | cm | 空 | 由后端校验 |
| `reference_last_z_cm` | 参考光最后基准点z（负值） | cm | 空 | 由后端校验 |
| `wavelength_nm` | 实际激光波长 | nm | 632.8 | > 0 |
| `pixel_x_um` | 相机实际横向像素间距 | μm | 4.4 | > 0 |
| `pixel_y_um` | 相机实际纵向像素间距 | μm | 4.4 | > 0 |
| `crop_columns` | 实际裁剪后列数M | px | 1200 | > 0 |
| `crop_rows` | 实际裁剪后行数N | px | 1200 | > 0 |
| `recording_distance_m` | 实际物面至记录面距离 | m | 空 | > 0 |
| `reconstruction_distance_m` | 软件采用再现距离 | m | 空 | > 0 |
| `median_window` | 软件实际中值奇数窗口边长（未做填0） | px | 空 | 由后端校验 |
| `wiener_setting` | 软件实际维纳参数0–100（原始含义见软件） | 原始参数 | 空 | 由后端校验 |

### 微波分光计实验（microwave-spectrometer）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `reflection_incidence_deg` | 实际入射角（相对法线） | ° | 3 | 3–200 | 反射 |
| `reflection_left_deg` | 左侧最大电流反射角幅值 | ° | 3 | 3–200 | 反射 |
| `reflection_right_deg` | 右侧最大电流反射角幅值 | ° | 3 | 3–200 | 反射 |
| `slit_angle_deg` | 离中央零位的角度幅值 | ° | 28 | 5–1000 | 单缝强度扫描 |
| `slit_left_ua` | 左侧实际表头电流 | μA | 28 | 5–1000 | 单缝强度扫描 |
| `slit_right_ua` | 右侧实际表头电流 | μA | 28 | 5–1000 | 单缝强度扫描 |
| `polar_angle_deg` | 接收器实际偏振角 | ° | 19 | 3–200 | 偏振 |
| `polar_current_ua` | 实际表头电流 | μA | 19 | 3–200 | 偏振 |
| `michelson_min_mm` | 连续极小位置读数 | mm | 6 | 6–100 | 迈克尔逊极小 |
| `michelson_max_mm` | 连续极大位置读数 | mm | 6 | 6–100 | 迈克尔逊极大 |
| `bragg_plane` | 晶面代码1/2/3 | 整数 | 41 | 5–1000 | 晶体扫描 |
| `bragg_normal_deg` | 入射线相对晶面法线角β | ° | 41 | 5–1000 | 晶体扫描 |
| `bragg_current_ua` | 实际表头电流 | μA | 41 | 5–1000 | 晶体扫描 |
| `bragg_peak_plane` | 已辨识峰晶面代码 | 整数 | 1 | 1–20 | 布拉格峰 |
| `bragg_peak_normal_deg` | 已辨识峰的法线入射角β | ° | 1 | 1–20 | 布拉格峰 |
| `bragg_peak_order` | 已辨识衍射级数k | 整数 | 1 | 1–20 | 布拉格峰 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `slit_width_mm` | 实测单缝宽a | mm | 40 | > 0 |
| `slit_left_min_deg` | 左第一极小的实际角度幅值 | ° | 空 | > 0 |
| `slit_right_min_deg` | 右第一极小的实际角度幅值 | ° | 空 | > 0 |
| `polar_dark_ua` | 实测暗电流（未独立测量按简化填0并说明） | μA | 0 | ≥ 0 |
| `lattice_constant_mm` | 模拟简单立方金属球点阵实测间距a | mm | 空 | > 0 |
| `reference_wavelength_mm` | 本台微波源实际参考波长 | mm | 空 | > 0 |

### 半导体探测器与α粒子能损实验（alpha-energy-loss）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `bias_voltage_v` | 实际探测器偏压 | V | 12 | 3–100 | 偏压选择 |
| `bias_peak_channel` | 同一241Am峰的实际峰位 | 道 | 12 | 3–100 | 偏压选择 |
| `bias_fwhm_channel` | 同一峰实际半高全宽 | 道 | 12 | 3–100 | 偏压选择 |
| `cal_peak_channel` | 刻度峰实际峰位d | 道 | 3 | 3–20 | 三源刻度 |
| `cal_fwhm_channel` | 刻度峰实际FWHM | 道 | 3 | 3–20 | 三源刻度 |
| `cal_energy_kev` | 所选刻度线已知能量 | keV | 3 | 3–20 | 三源刻度 |
| `unknown_peak_channel` | 未知源实际峰位 | 道 | 1 | 1–100 | 未知源 |
| `unknown_fwhm_channel` | 未知源实际FWHM | 道 | 1 | 1–100 | 未知源 |
| `unknown_candidate_code` | 人工比较后的候选核素代码 | 1–6 | 1 | 1–100 | 未知源 |
| `unknown_reference_kev` | 该候选所比较的参考谱线能量 | keV | 1 | 1–100 | 未知源 |
| `al_layers` | 铝箔累计片数（含0） | 整数 | 8 | 4–30 | 铝箔能损 |
| `al_peak_channel` | 实际全能峰峰位 | 道 | 8 | 4–30 | 铝箔能损 |
| `al_fwhm_channel` | 实际FWHM | 道 | 8 | 4–30 | 铝箔能损 |
| `mylar_layers` | Mylar累计片数（含0） | 整数 | 0 | 0–30 | 选测Mylar |
| `mylar_peak_channel` | 实际全能峰峰位 | 道 | 0 | 0–30 | 选测Mylar |
| `mylar_fwhm_channel` | 实际FWHM | 道 | 0 | 0–30 | 选测Mylar |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `selected_bias_v` | 综合峰位平台/分辨率选定的实际偏压 | V | 空 | > 0 |
| `al_density_g_cm3` | 铝密度（讲义2.7） | g/cm³ | 2.7 | > 0 |
| `al_molar_g_mol` | 铝摩尔质量（讲义27） | g/mol | 27 | > 0 |
| `mylar_density_g_cm3` | Mylar本次采用密度（未做选测填0） | g/cm³ | 0 | ≥ 0 |

### 液晶电光效应综合实验（liquid-crystal）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `eo_voltage_v` | 实际驱动电压 | V | 15 | 5–200 | 电光特性三次 |
| `eo_transmission_1` | 相对透过率第1次 | % | 15 | 5–200 | 电光特性三次 |
| `eo_transmission_2` | 相对透过率第2次 | % | 15 | 5–200 | 电光特性三次 |
| `eo_transmission_3` | 相对透过率第3次 | % | 15 | 5–200 | 电光特性三次 |
| `rise_t10_ms` | 光强上升10%实际时刻 | ms | 3 | 1–200 | 光响应实测游标 |
| `rise_t90_ms` | 光强上升90%实际时刻 | ms | 3 | 1–200 | 光响应实测游标 |
| `fall_t90_ms` | 光强下降90%实际时刻 | ms | 3 | 1–200 | 光响应实测游标 |
| `fall_t10_ms` | 光强下降10%实际时刻 | ms | 3 | 1–200 | 光响应实测游标 |
| `horizontal_angle_deg` | 水平实际视角（保留正负） | ° | 31 | 5–200 | horizontal视角 |
| `horizontal_open_pct` | 0V开通相对透过率 | % | 31 | 5–200 | horizontal视角 |
| `horizontal_closed_pct` | 2V关断相对透过率 | % | 31 | 5–200 | horizontal视角 |
| `vertical_angle_deg` | 垂直实际视角（保留正负） | ° | 31 | 5–200 | vertical视角 |
| `vertical_open_pct` | 0V开通相对透过率 | % | 31 | 5–200 | vertical视角 |
| `vertical_closed_pct` | 2V关断相对透过率 | % | 31 | 5–200 | vertical视角 |
| `matrix_row` | 实际核对像素行 | 1–16 | 0 | 0–256 | 选测矩阵记录 |
| `matrix_column` | 实际核对像素列 | 1–16 | 0 | 0–256 | 选测矩阵记录 |
| `matrix_state` | 本次实际观察1亮0暗 | 0/1 | 0 | 0–256 | 选测矩阵记录 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `response_voltage_v` | 时间响应实际驱动电压 | V | 2.20 | > 0 |
| `response_low_mv` | 响应光功率信号实际低平台 | mV | 空 | 由后端校验 |
| `response_high_mv` | 响应光功率信号实际高平台 | mV | 空 | 由后端校验 |
| `matrix_voltage_v` | 实际动态显示电压（未做矩阵填0） | V | 0 | ≥ 0 |

### 核磁共振检测、弛豫与成像实验（mri）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `fid_state` | 实际FID状态代码1–4 | 整数 | 4 | 4–4 | 四状态FID |
| `fid_sf_mhz` | 实际主频SF | MHz | 4 | 4–4 | 四状态FID |
| `fid_o1_hz` | 实际频率偏移O1 | Hz | 4 | 4–4 | 四状态FID |
| `t2_echo_ms` | CPMG实际回波中心时间（非回波间隔） | ms | 8 | 5–500 | CPMG包络 |
| `t2_amplitude` | 该回波实际包络幅值 | 原始单位 | 8 | 5–500 | CPMG包络 |
| `t1_delay_ms` | IR实际反转恢复延迟TI | ms | 10 | 5–500 | IR恢复 |
| `t1_signal` | IR实际信号（相位符号或幅值按模式） | 原始单位 | 10 | 5–500 | IR恢复 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `proton_gamma_mhz_t` | 本次采用质子γ/(2π)（须核对定义） | MHz/T | 空 | > 0 |
| `fid_p90_us` | 本次90°硬脉冲宽度P1 | μs | 空 | > 0 |
| `fid_tr_ms` | FID实际重复时间TR | ms | 空 | > 0 |
| `fid_sample_khz` | 实际采样率SW（以本机定义确认） | kHz | 空 | > 0 |
| `fid_points` | 每次实际采样点数TD | 整数 | 空 | > 0 |
| `fid_averages` | 实际累加次数NS | 整数 | 空 | > 0 |
| `ir_mode` | IR信号模式1相位校正有符号，2幅值（理想η模型） | 1/2 | 1 | 由后端校验 |
| `ir_inversion_factor` | IR采用反转系数η（理想180°为2） |  | 2 | > 0 |
| `relax_min_ms` | T1/T2搜索下限 | ms | 空 | > 0 |
| `relax_max_ms` | T1/T2搜索上限 | ms | 空 | > 0 |
| `image_tr_ms` | 本次成像TR | ms | 空 | > 0 |
| `image_te_ms` | 本次成像TE | ms | 空 | ≥ 0 |
| `image_fov_x_mm` | 本次横向视场FOV | mm | 空 | > 0 |
| `image_fov_y_mm` | 本次纵向视场FOV | mm | 空 | > 0 |
| `image_columns` | 实际重建矩阵列数 | 整数 | 空 | > 0 |
| `image_rows` | 实际重建矩阵行数 | 整数 | 空 | > 0 |
| `image_slice_mm` | 本次实际层厚 | mm | 空 | > 0 |

### 液体声速和声衰减的测量（liquid-ultrasound）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `water_position_mm` | 清水实际升降位置读数 | mm | 20 | 6–100 | 清水 |
| `water_arrival_us` | 同一底面一次反射实际到达时刻 | μs | 20 | 6–100 | 清水 |
| `water_amplitude_mv` | 该回波实际峰峰值 | mV | 20 | 6–100 | 清水 |
| `glycerol50_position_mm` | 50%甘油实际升降位置读数 | mm | 20 | 6–100 | 50%甘油 |
| `glycerol50_arrival_us` | 同一底面一次反射实际到达时刻 | μs | 20 | 6–100 | 50%甘油 |
| `glycerol50_amplitude_mv` | 该回波实际峰峰值 | mV | 20 | 6–100 | 50%甘油 |
| `glycerol75_position_mm` | 75%甘油实际升降位置读数 | mm | 20 | 6–100 | 75%甘油 |
| `glycerol75_arrival_us` | 同一底面一次反射实际到达时刻 | μs | 20 | 6–100 | 75%甘油 |
| `glycerol75_amplitude_mv` | 该回波实际峰峰值 | mV | 20 | 6–100 | 75%甘油 |
| `custom_position_mm` | 自选液体实际升降位置读数 | mm | 0 | 0–100 | 自选液体 |
| `custom_arrival_us` | 同一底面一次反射实际到达时刻 | μs | 0 | 0–100 | 自选液体 |
| `custom_amplitude_mv` | 该回波实际峰峰值 | mV | 0 | 0–100 | 自选液体 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `water_start_c` | 清水实际起始温度（自选未做填0） | ℃ | 空 | 由后端校验 |
| `water_end_c` | 清水实际结束温度（自选未做填0） | ℃ | 空 | 由后端校验 |
| `glycerol50_start_c` | 50%甘油实际起始温度（自选未做填0） | ℃ | 空 | 由后端校验 |
| `glycerol50_end_c` | 50%甘油实际结束温度（自选未做填0） | ℃ | 空 | 由后端校验 |
| `glycerol75_start_c` | 75%甘油实际起始温度（自选未做填0） | ℃ | 空 | 由后端校验 |
| `glycerol75_end_c` | 75%甘油实际结束温度（自选未做填0） | ℃ | 空 | 由后端校验 |
| `custom_start_c` | 自选液体实际起始温度（自选未做填0） | ℃ | 0 | 由后端校验 |
| `custom_end_c` | 自选液体实际结束温度（自选未做填0） | ℃ | 0 | 由后端校验 |
| `instrument_delta_mm` | 位置仪器误差限Δ（讲义0.01） | mm | 0.01 | > 0 |
| `fit_enabled` | 选测拟合法1执行0未做 | 0/1 | 0 | 由后端校验 |
| `custom_reference_m_s` | 自选液体独立声速参考（未做填0） | m/s | 0 | ≥ 0 |

### 磁耦合无线电能传输实验（wireless-power）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `scan_distance_cm` | 同轴线圈实际间距d | cm | 55 | 10–3000 | 50Ω频距扫描 |
| `scan_frequency_mhz` | 实际频率f | MHz | 55 | 10–3000 | 50Ω频距扫描 |
| `scan_input_v` | 输入Uv有效值 | V | 55 | 10–3000 | 50Ω频距扫描 |
| `scan_sense_mv` | 1Ω采样电阻Ui有效值 | mV | 55 | 10–3000 | 50Ω频距扫描 |
| `scan_phase_rad` | Uv/Ui相位差绝对值 | rad | 55 | 10–3000 | 50Ω频距扫描 |
| `scan_load_v` | 负载UL有效值 | V | 55 | 10–3000 | 50Ω频距扫描 |
| `scan_monitor_v` | 信号源监测有效值 | V | 55 | 10–3000 | 50Ω频距扫描 |
| `marker_distance_cm` | 谐振特征来自的实际间距 | cm | 3 | 1–3000 | 谐振标记 |
| `marker_frequency_mhz` | 实际辨识单峰/分裂谷的中心频率 | MHz | 3 | 1–3000 | 谐振标记 |
| `split_distance_cm` | 已确认分裂的实际间距 | cm | 0 | 0–100 | 选测分裂双峰 |
| `split_low_mhz` | 实际低频峰频率 | MHz | 0 | 0–100 | 选测分裂双峰 |
| `split_high_mhz` | 实际高频峰频率 | MHz | 0 | 0–100 | 选测分裂双峰 |
| `load_distance_cm` | 变阻实验实际间距 | cm | 0 | 0–3000 | 选测变阻负载 |
| `load_frequency_mhz` | 实际固定频率（须等于本次f0） | MHz | 0 | 0–3000 | 选测变阻负载 |
| `load_resistance_ohm` | 实际纯电阻负载RL | Ω | 0 | 0–3000 | 选测变阻负载 |
| `load_input_v` | 输入Uv有效值 | V | 0 | 0–3000 | 选测变阻负载 |
| `load_sense_mv` | 1Ω采样电阻Ui有效值 | mV | 0 | 0–3000 | 选测变阻负载 |
| `load_phase_rad` | Uv/Ui相位差绝对值 | rad | 0 | 0–3000 | 选测变阻负载 |
| `load_load_v` | 负载UL有效值 | V | 0 | 0–3000 | 选测变阻负载 |
| `load_monitor_v` | 信号源监测有效值 | V | 0 | 0–3000 | 选测变阻负载 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `sense_resistance_ohm` | 实际电流采样电阻（课程1Ω） | Ω | 1 | > 0 |
| `matched_load_ohm` | 基础匹配电阻实际值（课程50Ω） | Ω | 50 | > 0 |
| `q1` | 发射回路本次采用Q1（须说明测量/估计） |  | 10.2 | > 0 |
| `q2` | 接收回路本次采用Q2（须说明测量/估计） |  | 10.2 | > 0 |

### 红外光谱物质鉴定与薄膜折射率（infrared-spectrum）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `spectrum_sample` | 原始谱样品代码1–4 | 整数 | 24 | 20–20000 | 实际原始谱 |
| `spectrum_wavenumber_cm` | 实际波数 | cm⁻¹ | 24 | 20–20000 | 实际原始谱 |
| `spectrum_mode` | 模式1透过率% 2吸光度 | 1/2 | 24 | 20–20000 | 实际原始谱 |
| `spectrum_value` | 该模式原始谱纵坐标 | %或A | 24 | 20–20000 | 实际原始谱 |
| `peak_wavenumber_cm` | 定性样品实际吸收峰位置 | cm⁻¹ | 5 | 1–200 | 定性峰比较 |
| `peak_reference_cm` | 人工选择的参考吸收位置（附归属与来源） | cm⁻¹ | 5 | 1–200 | 定性峰比较 |
| `fringe_sample` | 薄膜样品代码2/3/4 | 整数 | 9 | 3–1000 | 同类极大间隔 |
| `fringe_low_cm` | 低波数端实际透射极大 | cm⁻¹ | 9 | 3–1000 | 同类极大间隔 |
| `fringe_high_cm` | 高波数端实际透射极大 | cm⁻¹ | 9 | 3–1000 | 同类极大间隔 |
| `fringe_order_intervals` | 两端间完整同类极大间隔数x | 整数 | 9 | 3–1000 | 同类极大间隔 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `pp_thin_um` | 本次薄PP实际厚度（讲义示例7.8） | μm | 7.8 | > 0 |
| `pp_thick_um` | 本次厚PP实际厚度（讲义示例13.6） | μm | 13.6 | > 0 |
| `pe_thickness_um` | 本次PE实际厚度 | μm | 空 | > 0 |
| `scan_count` | 本次实际扫描次数（讲义32） | 整数 | 32 | > 0 |
| `resolution_cm` | 本次实际分辨率（讲义4） | cm⁻¹ | 4 | > 0 |
| `sample_mass_mg` | 压片实际待测样品质量（非压片法填0并说明） | mg | 空 | ≥ 0 |
| `kbr_mass_mg` | 压片实际KBr质量（非压片法填0并说明） | mg | 空 | ≥ 0 |

### 气体、液体和固体质量与密度测量（mass-density）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `large_diameter_mm` | 大瓶外径D | mm | 3 | 3–100 | large_diameter_mm |
| `large_height_mm` | 大瓶总高L | mm | 3 | 3–100 | large_height_mm |
| `large_wall_mm` | 大瓶侧壁厚δ0 | mm | 3 | 3–100 | large_wall_mm |
| `large_top_mm` | 大瓶上板厚δ1 | mm | 3 | 3–100 | large_top_mm |
| `large_bottom_mm` | 大瓶下板厚δ2 | mm | 3 | 3–100 | large_bottom_mm |
| `large_gauge_mpa` | 大瓶实际负表压 | MPa | 6 | 3–100 | large气瓶 |
| `large_total_g` | 瓶与剩余空气实际总质量 | g | 6 | 3–100 | large气瓶 |
| `small_gauge_mpa` | 小瓶实际负表压 | MPa | 6 | 3–100 | small气瓶 |
| `small_total_g` | 瓶与剩余空气实际总质量 | g | 6 | 3–100 | small气瓶 |
| `cal_mass_g` | 传感器实际标准砝码质量 | g | 6 | 3–100 | 力敏定标 |
| `cal_voltage_mv` | 实际定标输出电压 | mV | 6 | 3–100 | 力敏定标 |
| `regular_material` | 规则柱材质代码1/2/3 | 整数 | 3 | 3–3 | 规则柱质量 |
| `regular_air_mv` | 该柱空气中实际输出 | mV | 3 | 3–3 | 规则柱质量 |
| `geometry_material` | 几何测量对应材质代码1/2/3 | 整数 | 9 | 9–100 | 规则柱几何 |
| `geometry_diameter_mm` | 柱实际直径 | mm | 9 | 9–100 | 规则柱几何 |
| `geometry_height_mm` | 柱实际高度 | mm | 9 | 9–100 | 规则柱几何 |
| `hydro_material` | 不规则固体材质2黄铜3钢 | 整数 | 2 | 2–100 | 水与待测液体静力称衡 |
| `hydro_air_mv` | 同一固体空气中实际输出 | mV | 2 | 2–100 | 水与待测液体静力称衡 |
| `hydro_water_mv` | 完全浸水实际输出 | mV | 2 | 2–100 | 水与待测液体静力称衡 |
| `hydro_liquid_mv` | 同一固体完全浸未知液体实际输出 | mV | 2 | 2–100 | 水与待测液体静力称衡 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `gas_start_c` | 气体实验开始温度 | ℃ | 空 | 由后端校验 |
| `gas_end_c` | 气体实验结束温度 | ℃ | 空 | 由后端校验 |
| `ambient_pa` | 当地实际大气绝对压强 | Pa | 空 | > 0 |
| `small_volume_ml` | 按小瓶编号查得容积 | mL | 空 | > 0 |
| `small_volume_u_ml` | 小瓶容积标准不确定度（未评估填0） | mL | 0 | 由后端校验 |
| `caliper_delta_mm` | 卡尺读数误差限（按矩形） | mm | 空 | 由后端校验 |
| `temperature_delta_c` | 温度计误差限（按矩形） | ℃ | 空 | 由后端校验 |
| `air_molar_g_mol` | 采用空气摩尔质量 | g/mol | 28.8 | > 0 |
| `gas_standard_mode` | 空气标准态1讲义简化2含气压湿度近似 | 1/2 | 1 | 由后端校验 |
| `relative_humidity_pct` | 实际相对湿度（简化未测填0） | % | 0 | 由后端校验 |
| `saturation_vapor_pa` | 本次温度饱和水汽压（简化未测填0） | Pa | 0 | 由后端校验 |
| `gravity_m_s2` | 本次采用重力加速度 | m/s² | 9.794 | > 0 |
| `water_density_kg_m3` | 实际水温查得水密度 | kg/m³ | 空 | > 0 |
| `water_density_u_kg_m3` | 水密度标准不确定度（未评估填0） | kg/m³ | 0 | 由后端校验 |
| `water_temperature_c` | 稳定水温 | ℃ | 空 | 由后端校验 |
| `work_start_v` | 传感器开始工作电压 | V | 空 | 由后端校验 |
| `work_end_v` | 传感器结束工作电压 | V | 空 | 由后端校验 |
| `air_zero_mv` | 空气称量实际重新调零后零点 | mV | 空 | 由后端校验 |
| `water_zero_mv` | 水浸称量实际重新调零后零点 | mV | 空 | 由后端校验 |
| `liquid_zero_mv` | 未知液体实际重新调零后零点 | mV | 空 | 由后端校验 |
| `voltage_delta_mv` | 输出电压误差限（每个读数及独立零点，矩形） | mV | 空 | 由后端校验 |

### 多普勒效应综合实验（doppler）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `direct_velocity_m_s` | 水平红外直射光电门实际有符号速度 | m/s | 5 | 3–500 | 水平红外直射 |
| `direct_frequency_hz` | 同时实际接收频率 | Hz | 5 | 3–500 | 水平红外直射 |
| `reflection_velocity_m_s` | 水平反射光电门实际有符号速度 | m/s | 5 | 3–500 | 水平反射 |
| `reflection_frequency_hz` | 同时实际接收频率 | Hz | 5 | 3–500 | 水平反射 |
| `fall_time_s` | 自由落体实际采样时刻 | s | 9 | 3–500 | 自由落体 |
| `fall_frequency_hz` | 实际接收频率 | Hz | 9 | 3–500 | 自由落体 |
| `fall_use` | 本次拟合选用1/0 | 0/1 | 9 | 3–500 | 自由落体 |
| `spring_time_s` | 简谐实际采样时刻 | s | 30 | 5–1500 | 简谐原始序列 |
| `spring_frequency_hz` | 实际接收频率 | Hz | 30 | 5–1500 | 简谐原始序列 |
| `spring_peak_cycle` | 同一相位频率最大值累计周期号 | 整数 | 3 | 2–500 | 简谐同相位峰 |
| `spring_peak_time_s` | 该最大值实际时刻 | s | 3 | 2–500 | 简谐同相位峰 |
| `newton_trial` | 实际试次编号（每布局唯一） | 整数 | 20 | 12–5000 | 牛顿各试次原始频率 |
| `newton_layout` | 布局1竖直2水平直射3水平反射 | 整数 | 20 | 12–5000 | 牛顿各试次原始频率 |
| `newton_mass_kg` | 该试次实际砝码+托质量m | kg | 20 | 12–5000 | 牛顿各试次原始频率 |
| `newton_time_s` | 该试次实际采样时刻 | s | 20 | 12–5000 | 牛顿各试次原始频率 |
| `newton_frequency_hz` | 该时刻实际接收频率 | Hz | 20 | 12–5000 | 牛顿各试次原始频率 |
| `newton_use` | 该试次拟合选用1/0 | 0/1 | 20 | 12–5000 | 牛顿各试次原始频率 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `source_hz` | 本次开机调谐实际声源f0 | Hz | 空 | > 0 |
| `temperature_c` | 实际室温 | ℃ | 空 | 由后端校验 |
| `reference_g` | 本次独立重力加速度参考 | m/s² | 9.794 | > 0 |
| `velocity_sound_mode` | 换速度声速来源1温度理论2直射3反射 | 1/2/3 | 1 | 由后端校验 |
| `reflection_model` | 反射换算1课程低速近似2精确 | 1/2 | 1 | 由后端校验 |
| `spring_added_kg` | 静态加挂砝码质量 | kg | 空 | > 0 |
| `spring_extension_m` | 加挂后实际伸长增量 | m | 空 | > 0 |
| `spring_oscillator_kg` | 实际振动落锤组件质量 | kg | 空 | > 0 |
| `vertical_M_kg` | 竖直落锤实际质量M | kg | 空 | > 0 |
| `horizontal_direct_M_kg` | 水平直射小车+IR组件M（未做填0） | kg | 0 | 由后端校验 |
| `horizontal_reflect_M_kg` | 水平反射小车+白屏M（未做填0） | kg | 0 | 由后端校验 |
| `vertical_friction` | 竖直采用滑轮摩擦C（课程0.07） |  | 0.07 | 由后端校验 |
| `horizontal_friction` | 水平采用滑轮摩擦C（须本次确认） |  | 0.07 | 由后端校验 |
| `pulley_equivalent_kg` | 本次大滑轮等效质量J/R²（课程0.0264） | kg | 0.0264 | 由后端校验 |
| `horizontal_angle_deg` | 导轨沿运动方向下倾为正（未做填0） | ° | 0 | 由后端校验 |

### 智能小车动力学组合实验（smart-cart-dynamics）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `pre_time_s` | 实际时间 | s | 6 | 3–10000 | 预备匀速记录 |
| `pre_position_m` | 实际位置 | m | 6 | 3–10000 | 预备匀速记录 |
| `pre_velocity_m_s` | 仪器实际速度 | m/s | 6 | 3–10000 | 预备匀速记录 |
| `pre_acceleration_m_s2` | 仪器实际加速度 | m/s² | 6 | 3–10000 | 预备匀速记录 |
| `newton_kind` | 代码1变拉力2变车质量 | 整数 | 40 | 24–10000 | 牛顿原始序列 |
| `newton_trial` | 本类实际试次编号 | 整数 | 40 | 24–10000 | 牛顿原始序列 |
| `newton_cart_kg` | 实际小车及所加质量M | kg | 40 | 24–10000 | 牛顿原始序列 |
| `newton_hanger_kg` | 实际挂码盘与砝码总质量 | kg | 40 | 24–10000 | 牛顿原始序列 |
| `newton_time_s` | 实际采样时刻 | s | 40 | 24–10000 | 牛顿原始序列 |
| `newton_position_m` | 实际位置 | m | 40 | 24–10000 | 牛顿原始序列 |
| `newton_force_n` | 力传感器原始牵引力 | N | 40 | 24–10000 | 牛顿原始序列 |
| `newton_use` | 拟合选用1/0（单连续区间） | 0/1 | 40 | 24–10000 | 牛顿原始序列 |
| `collision_kind` | 代码1弹性2粘连3反冲 | 整数 | 54 | 54–10000 | 碰撞完整记录 |
| `collision_trial` | 本类实际试次编号 | 整数 | 54 | 54–10000 | 碰撞完整记录 |
| `collision_red_kg` | 红车实际质量（含端部附件） | kg | 54 | 54–10000 | 碰撞完整记录 |
| `collision_blue_kg` | 蓝车实际质量（含端部附件） | kg | 54 | 54–10000 | 碰撞完整记录 |
| `collision_time_s` | 两车同步实际时刻 | s | 54 | 54–10000 | 碰撞完整记录 |
| `collision_red_m_s` | 红车实际有符号速度 | m/s | 54 | 54–10000 | 碰撞完整记录 |
| `collision_blue_m_s` | 蓝车实际有符号速度 | m/s | 54 | 54–10000 | 碰撞完整记录 |
| `collision_phase` | 阶段0未选1碰撞前2碰撞后 | 0/1/2 | 54 | 54–10000 | 碰撞完整记录 |
| `osc_cart_kg` | 振动小车含挂钩/配重实际总质量 | kg | 3 | 3–30 | 振动周期 |
| `osc_first_s` | 首个同相位峰实际时刻 | s | 3 | 3–30 | 振动周期 |
| `osc_last_s` | 末个同相位峰实际时刻 | s | 3 | 3–30 | 振动周期 |
| `osc_periods` | 两个峰之间完整周期数 | 整数 | 3 | 3–30 | 振动周期 |
| `static_layout` | 静态弹簧代码1/2/3/4 | 整数 | 20 | 12–10000 | 静态劲度 |
| `static_position_m` | 静止时实际位移（同布局统一零位） | m | 20 | 12–10000 | 静态劲度 |
| `static_force_n` | 同方向外部保持拉力实际值 | N | 20 | 12–10000 | 静态劲度 |
| `wave_cart_kg` | 本组振动实际总车质量 | kg | 0 | 0–10000 | 选测完整振动波形 |
| `wave_time_s` | 实际时间 | s | 0 | 0–10000 | 选测完整振动波形 |
| `wave_position_m` | 实际位置 | m | 0 | 0–10000 | 选测完整振动波形 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `force_zero_n` | 本次牵引/静态外力传感器实测零点 | N | 空 | 由后端校验 |
| `spring_effective_total_kg` | 两根弹簧本次采用有效质量总和（未评估填0并说明） | kg | 0 | ≥ 0 |
| `reference_cart_kg` | 同质量变拉力时电子天平实测车质量 | kg | 空 | > 0 |

### 电热法测量焦耳热功当量（joule-equivalent）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `time_s` | 实际等间隔记录时刻 | s | 31 | 5–1000 | 连续加热温度 |
| `pt_voltage_v` | PT1000恒流下实际电压 | V | 31 | 5–1000 | 连续加热温度 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `water_mass_g` | 实际水净质量 | g | 210 | > 0 |
| `cup_mass_g` | 实际铜量热筒质量 | g | 空 | > 0 |
| `heater_capacity_j_k` | 加热器/搅拌器总热容 | J/K | 64.35 | > 0 |
| `water_c_j_g_k` | 采用水比热 | J/(g·K) | 4.18 | > 0 |
| `cup_c_j_g_k` | 采用铜比热 | J/(g·K) | 0.389 | > 0 |
| `pt_current_ma` | PT1000本次实际标准恒流 | mA | 1 | > 0 |
| `pt_r0_ohm` | 采用PT1000零度电阻 | Ω | 1000 | > 0 |
| `ambient_c` | 实际稳定环境温度 | ℃ | 空 | 由后端校验 |
| `heater_start_v` | 记录区间开始加热电压 | V | 空 | > 0 |
| `heater_end_v` | 记录区间结束加热电压 | V | 空 | > 0 |
| `heater_start_a` | 记录区间开始加热电流 | A | 空 | > 0 |
| `heater_end_a` | 记录区间结束加热电流 | A | 空 | > 0 |

### 空气热机循环与输出效率（air-heat-engine）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `scan_heater_v` | 空载实际加热电压 | V | 5 | 5–1000 | 空载不同冷热条件 |
| `scan_hot_c` | 实际热端温度 | ℃ | 5 | 5–1000 | 空载不同冷热条件 |
| `scan_cold_c` | 实际冷端温度 | ℃ | 5 | 5–1000 | 空载不同冷热条件 |
| `scan_rpm` | 实际飞轮转速 | rpm | 5 | 5–1000 | 空载不同冷热条件 |
| `scan_area_v2` | 本次完整XY循环实际面积 | V² | 5 | 5–1000 | 空载不同冷热条件 |
| `load_hot_c` | 负载实际热端温度 | ℃ | 6 | 6–1000 | 稳定负载扫描 |
| `load_cold_c` | 实际冷端温度 | ℃ | 6 | 6–1000 | 稳定负载扫描 |
| `load_rpm` | 实际飞轮转速 | rpm | 6 | 6–1000 | 稳定负载扫描 |
| `load_torque_raw` | 实际力矩原始示数（按所选单位） | 原始 | 6 | 6–1000 | 稳定负载扫描 |
| `load_heater_v` | 同次实际加热电压 | V | 6 | 6–1000 | 稳定负载扫描 |
| `load_heater_a` | 同次实际加热电流 | A | 6 | 6–1000 | 稳定负载扫描 |
| `pv_scan_index` | 对应空载组行号1起 | 整数 | 0 | 0–20000 | 选测完整XY循环 |
| `pv_x_v` | 顺序采集体积X通道电压 | V | 0 | 0–20000 | 选测完整XY循环 |
| `pv_y_v` | 同步压强Y通道电压 | V | 0 | 0–20000 | 选测完整XY循环 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `cycle_area_j_v2` | 本次XY面积标定（课程0.288） | J/V² | 0.288 | > 0 |
| `torque_unit` | 力矩原始单位1Nm，2mN·m | 1/2 | 1 | 由后端校验 |

### 望远镜原理与太阳黑子观测（telescope-sunspots）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `ruler_a_cm` | 毫米尺实际位置a | cm | 3 | 3–200 | 简易望远镜 |
| `objective_b_cm` | 物镜实际位置b | cm | 3 | 3–200 | 简易望远镜 |
| `image_c_cm` | 白屏实像实际位置c | cm | 3 | 3–200 | 简易望远镜 |
| `eyepiece_d_cm` | 测微目镜实际位置d | cm | 3 | 3–200 | 简易望远镜 |
| `ruler_span_mm` | 直接看到的毫米尺刻线长度L | mm | 3 | 3–200 | 简易望远镜 |
| `image_divisions` | 同时对应的镜中刻线格数e | 格 | 3 | 3–200 | 简易望远镜 |
| `spot_group_id` | 本次黑子群编号 | 整数 | 3 | 0–200 | 实际太阳黑子群 |
| `spot_class` | 人工形态分类代码1–9 | 整数 | 3 | 0–200 | 实际太阳黑子群 |
| `spot_count` | 本群本影黑点实际个数 | 整数 | 3 | 0–200 | 实际太阳黑子群 |
| `spot_latitude_deg` | 面积重心日面纬度（北正） | ° | 3 | 0–200 | 实际太阳黑子群 |
| `spot_cmd_deg` | 面积重心中经距（西正） | ° | 3 | 0–200 | 实际太阳黑子群 |
| `spot_group_r_mm` | 本群重心到日面中心距离 | mm | 3 | 0–200 | 实际太阳黑子群 |
| `spot_group_area_mm2` | 本群投影实际方格面积 | mm² | 3 | 0–200 | 实际太阳黑子群 |
| `spot_largest_r_mm` | 最大黑子重心距日面中心 | mm | 3 | 0–200 | 实际太阳黑子群 |
| `spot_largest_area_mm2` | 本群最大单黑子投影面积 | mm² | 3 | 0–200 | 实际太阳黑子群 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `eyepiece_magnification` | 本次测微目镜倍率（课程20） |  | 20 | > 0 |
| `observation_year` | 实际UTC观测年 | 年 | 空 | 由后端校验 |
| `observation_month` | 实际UTC观测月 | 月 | 空 | 由后端校验 |
| `observation_day` | 实际UTC观测日 | 日 | 空 | 由后端校验 |
| `observation_ut_hour` | 实际UTC小时（含分钟/秒折算） | h | 空 | 由后端校验 |
| `solar_p_deg` | 当日0h日轴方位角P（实际星历来源附后） | ° | 空 | 由后端校验 |
| `solar_b0_deg` | 当日0h中心纬度B0 | ° | 空 | 由后端校验 |
| `solar_l0_today_deg` | 当日0h中心经度L0 | ° | 空 | 由后端校验 |
| `solar_l0_next_deg` | 次日0h中心经度L0 | ° | 空 | 由后端校验 |
| `solar_radius_mm` | 本次照片/方格图上的太阳圆半径 | mm | 空 | > 0 |
| `station_k` | 本次台站相对数换算系数k |  | 1 | > 0 |

### 十一线电位差计实验（potentiometer）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `standard_target_v_m` | 目标梯度（依次0.1、0.2、0.3） | V/m | 3 | 3–2000 | 工作电流标准化 |
| `standard_length_m` | 实际标准平衡长度 | m | 3 | 3–2000 | 工作电流标准化 |
| `cell_id` | 电池1=A、2=B、3=两节串联 | 编号 | 3 | 3–2000 | 电池开路电动势 |
| `cell_standard_m` | 本次标准平衡长度 | m | 3 | 3–2000 | 电池开路电动势 |
| `cell_open_m` | 本次开路平衡长度 | m | 3 | 3–2000 | 电池开路电动势 |
| `loaded_cell_id` | 电池1=A、2=B | 编号 | 2 | 2–2000 | 电池负载测量 |
| `loaded_standard_m` | 本次标准平衡长度 | m | 2 | 2–2000 | 电池负载测量 |
| `loaded_length_m` | 加载后平衡长度 | m | 2 | 2–2000 | 电池负载测量 |
| `loaded_external_ohm` | 实际外接电阻 | Ω | 2 | 2–2000 | 电池负载测量 |
| `voltage_indicated_v` | 待校表示值 | V | 6 | 3–2000 | 电压表校准 |
| `voltage_standard_m` | 本次标准平衡长度 | m | 6 | 3–2000 | 电压表校准 |
| `voltage_length_m` | 待校电压平衡长度 | m | 6 | 3–2000 | 电压表校准 |
| `current_indicated_ma` | 待校表示值 | mA | 0 | 0–2000 | 选测电流表校准 |
| `current_standard_m` | 本次标准平衡长度 | m | 0 | 0–2000 | 选测电流表校准 |
| `current_length_m` | 标准电阻电压平衡长度 | m | 0 | 0–2000 | 选测电流表校准 |
| `resistance_standard_ohm` | 实际标准电阻 | Ω | 0 | 0–2000 | 选测标准电阻比较法 |
| `resistance_standard_m` | 本次标准电池平衡长度 | m | 0 | 0–2000 | 选测标准电阻比较法 |
| `resistance_ref_m` | 标准电阻电压平衡长度 | m | 0 | 0–2000 | 选测标准电阻比较法 |
| `resistance_unknown_m` | 待测电阻电压平衡长度 | m | 0 | 0–2000 | 选测标准电阻比较法 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `room_c` | 实际室温 | ℃ | 空 | 由后端校验 |
| `standard_emf_20_v` | 采用标准电池20℃电势 | V | 1.0186 | 由后端校验 |
| `voltage_fullscale_v` | 待校电压表满量程 | V | 空 | 由后端校验 |
| `voltage_nominal_class` | 表头标注准确度等级 | % | 空 | 由后端校验 |
| `current_standard_ohm` | 选测电流表标准电阻（未做填0） | Ω | 0 | 由后端校验 |
| `current_fullscale_ma` | 选测电流表满量程（未做填0） | mA | 0 | 由后端校验 |
| `current_nominal_class` | 选测电流表标注等级（未做填0） | % | 0 | 由后端校验 |

### 直流电桥：惠斯登与开尔文电桥（dc-bridges）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `qj_nominal_ohm` | 色环标称值 | Ω | 3 | 3–2000 | QJ23测量 |
| `qj_ratio` | 实际倍率R1/R2 | 倍 | 3 | 3–2000 | QJ23测量 |
| `qj_dial_ohm` | 平衡测量盘R0 | Ω | 3 | 3–2000 | QJ23测量 |
| `qj_class_pct` | 本档等级指数a | % | 3 | 3–2000 | QJ23测量 |
| `qj_reference_ohm` | 本档基准值RN（测量盘单位） | Ω | 3 | 3–2000 | QJ23测量 |
| `single_nominal_ohm` | 标称值 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_r1_ohm` | R1 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_r2_ohm` | R2 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_r0_ohm` | 平衡R0 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_u1_ohm` | R1标准不确定度 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_u2_ohm` | R2标准不确定度 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_u0_ohm` | R0标准不确定度 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_delta_r0_ohm` | 失衡时R0变化绝对值 | Ω | 3 | 3–2000 | 自组单臂电桥 |
| `single_delta_n` | 对应实际偏转格数绝对值 | 格 | 3 | 3–2000 | 自组单臂电桥 |
| `swap_r0_ohm` | 交换前平衡R0 | Ω | 0 | 0–2000 | 选测互易法 |
| `swap_r0_prime_ohm` | 交换后平衡R0′ | Ω | 0 | 0–2000 | 选测互易法 |
| `swap_u0_ohm` | R0标准不确定度 | Ω | 0 | 0–2000 | 选测互易法 |
| `swap_uprime_ohm` | R0′标准不确定度 | Ω | 0 | 0–2000 | 选测互易法 |
| `kelvin_material` | 金属样品编号1/2/3 | 编号 | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_mode` | 1匹配、2故意失配 | 编号 | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_length_mm` | 两电位接点实际长度 | mm | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_r1_ohm` | R1 | Ω | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_r2_ohm` | R2 | Ω | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_r3_ohm` | R3 | Ω | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_r4_ohm` | R4 | Ω | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_link_ohm` | 连接线r实际估计值 | Ω | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_forward_ohm` | 正向标准RN总读数 | Ω | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `kelvin_reverse_ohm` | 反向标准RN总读数 | Ω | 9 | 9–2000 | 开尔文匹配/失配对照 |
| `wire_material` | 对应样品编号1/2/3 | 编号 | 15 | 15–2000 | 三种金属五次测径 |
| `wire_diameter_mm` | 原始测径读数 | mm | 15 | 15–2000 | 三种金属五次测径 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `qj_supply_v` | QJ23实际电源电压 | V | 空 | 由后端校验 |
| `single_supply_v` | 自组电桥实际电源电压 | V | 空 | 由后端校验 |
| `diameter_zero_mm` | 测微计实际零点读数 | mm | 0 | 由后端校验 |
| `diameter_limit_mm` | 测微计误差限 | mm | 0.004 | 由后端校验 |

### 非线性元件伏安特性测量（nonlinear-elements）

| data 字段 | 含义 | 单位 | 初始数量 | 范围 | 组 |
| --- | --- | --- | --- | --- | --- |
| `lamp_v` | 灯两端实际电压 | V | 30 | 5–2000 | 白炽灯 |
| `lamp_ma` | 灯实际电流 | mA | 30 | 5–2000 | 白炽灯 |
| `led_color` | 1红、2绿、3蓝 | 编号 | 30 | 12–2000 | 红绿蓝LED |
| `led_v` | 实际电压 | V | 30 | 12–2000 | 红绿蓝LED |
| `led_ma` | 实际电流 | mA | 30 | 12–2000 | 红绿蓝LED |
| `led_fit` | 人工选直线外推段0否1是 | 0/1 | 30 | 12–2000 | 红绿蓝LED |
| `device_kind` | 1稳压2雪崩3肖特基4开关5光电三极管 | 编号 | 0 | 0–2000 | 选测其他元件 |
| `device_trace` | 同元件不同光照/扫描曲线编号（正整数） | 编号 | 0 | 0–2000 | 选测其他元件 |
| `device_v` | 实际带符号电压 | V | 0 | 0–2000 | 选测其他元件 |
| `device_ma` | 实际带符号电流 | mA | 0 | 0–2000 | 选测其他元件 |
| `application_kind` | 1光电门2整流前3整流后4滤波后5稳压后 | 编号 | 0 | 0–2000 | 选测应用电路实际波形 |
| `application_time_s` | 实际采样时刻 | s | 0 | 0–2000 | 选测应用电路实际波形 |
| `application_voltage_v` | 实际输出电压 | V | 0 | 0–2000 | 选测应用电路实际波形 |

| parameters 字段 | 含义 | 单位 | 初始值 | 下限 |
| --- | --- | --- | --- | --- |
| `sample_rate_hz` | 采用传感器采样率 | Hz | 20 | 由后端校验 |
| `lamp_current_limit_ma` | 本次灯电流量程 | mA | 2000 | 由后端校验 |
| `led_current_limit_ma` | LED本次额定允许电流上限（按实物） | mA | 空 | 由后端校验 |
| `device_current_limit_ma` | 选测其他元件本次安全电流上限（未做填0） | mA | 0 | 由后端校验 |
