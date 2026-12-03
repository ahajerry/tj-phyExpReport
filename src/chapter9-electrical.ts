import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const cols = (group: string, count: number, minCount: number, fields: string[][]): MeasurementSpec[] =>
  fields.map(([id, label, unit]) => ({ id, label, unit, group, count, minCount, maxCount: 2000 }))
const param = (id: string, label: string, unit: string, initial?: string) => ({
  id,
  label,
  unit,
  ...(initial ? { initial } : {}),
})
export const chapter9Electrical: StructuredExperiment[] = [
  {
    id: "potentiometer",
    title: "十一线电位差计实验",
    note: "课程9.40。标准电池按实际室温修正，每组记录本次标准平衡长度，不能将重调前梯度用于重调后数据。十一米线在0.2V/m时只能补偿2.2V，两节串联可重新标准化至合适梯度（上限0.3V/m），记录实际值。校准曲线给出示值误差与反号修正值；等级仅为已测刻度的覆盖估计。选测电流表/电阻未做可删至0行。",
    measurements: [
      ...cols("工作电流标准化", 3, 3, [
        ["standard_target_v_m", "目标梯度（依次0.1、0.2、0.3）", "V/m"],
        ["standard_length_m", "实际标准平衡长度", "m"],
      ]),
      ...cols("电池开路电动势", 3, 3, [
        ["cell_id", "电池1=A、2=B、3=两节串联", "编号"],
        ["cell_standard_m", "本次标准平衡长度", "m"],
        ["cell_open_m", "本次开路平衡长度", "m"],
      ]),
      ...cols("电池负载测量", 2, 2, [
        ["loaded_cell_id", "电池1=A、2=B", "编号"],
        ["loaded_standard_m", "本次标准平衡长度", "m"],
        ["loaded_length_m", "加载后平衡长度", "m"],
        ["loaded_external_ohm", "实际外接电阻", "Ω"],
      ]),
      ...cols("电压表校准", 6, 3, [
        ["voltage_indicated_v", "待校表示值", "V"],
        ["voltage_standard_m", "本次标准平衡长度", "m"],
        ["voltage_length_m", "待校电压平衡长度", "m"],
      ]),
      ...cols("选测电流表校准", 0, 0, [
        ["current_indicated_ma", "待校表示值", "mA"],
        ["current_standard_m", "本次标准平衡长度", "m"],
        ["current_length_m", "标准电阻电压平衡长度", "m"],
      ]),
      ...cols("选测标准电阻比较法", 0, 0, [
        ["resistance_standard_ohm", "实际标准电阻", "Ω"],
        ["resistance_standard_m", "本次标准电池平衡长度", "m"],
        ["resistance_ref_m", "标准电阻电压平衡长度", "m"],
        ["resistance_unknown_m", "待测电阻电压平衡长度", "m"],
      ]),
    ],
    parameters: [
      param("room_c", "实际室温", "℃"),
      param("standard_emf_20_v", "采用标准电池20℃电势", "V", "1.0186"),
      param("voltage_fullscale_v", "待校电压表满量程", "V"),
      param("voltage_nominal_class", "表头标注准确度等级", "%"),
      param("current_standard_ohm", "选测电流表标准电阻（未做填0）", "Ω", "0"),
      param("current_fullscale_ma", "选测电流表满量程（未做填0）", "mA", "0"),
      param("current_nominal_class", "选测电流表标注等级（未做填0）", "%", "0"),
    ],
  },
  {
    id: "dc-bridges",
    title: "直流电桥：惠斯登与开尔文电桥",
    note: "课程9.41两份讲义。QJ23与自组单臂各测三个量级电阻；自组记录桥臂标准不确定度及实际失衡格数。开尔文三种金属各至少两长度、正反向读数，五次测径；匹配桥臂与故意失配对照，记录连接线电阻估计用于更正项。正反读数取平均仅减弱热电势，不保证全部消除。选测互易法可0行。",
    measurements: [
      ...cols("QJ23测量", 3, 3, [
        ["qj_nominal_ohm", "色环标称值", "Ω"],
        ["qj_ratio", "实际倍率R1/R2", "倍"],
        ["qj_dial_ohm", "平衡测量盘R0", "Ω"],
        ["qj_class_pct", "本档等级指数a", "%"],
        ["qj_reference_ohm", "本档基准值RN（测量盘单位）", "Ω"],
      ]),
      ...cols("自组单臂电桥", 3, 3, [
        ["single_nominal_ohm", "标称值", "Ω"],
        ["single_r1_ohm", "R1", "Ω"],
        ["single_r2_ohm", "R2", "Ω"],
        ["single_r0_ohm", "平衡R0", "Ω"],
        ["single_u1_ohm", "R1标准不确定度", "Ω"],
        ["single_u2_ohm", "R2标准不确定度", "Ω"],
        ["single_u0_ohm", "R0标准不确定度", "Ω"],
        ["single_delta_r0_ohm", "失衡时R0变化绝对值", "Ω"],
        ["single_delta_n", "对应实际偏转格数绝对值", "格"],
      ]),
      ...cols("选测互易法", 0, 0, [
        ["swap_r0_ohm", "交换前平衡R0", "Ω"],
        ["swap_r0_prime_ohm", "交换后平衡R0′", "Ω"],
        ["swap_u0_ohm", "R0标准不确定度", "Ω"],
        ["swap_uprime_ohm", "R0′标准不确定度", "Ω"],
      ]),
      ...cols("开尔文匹配/失配对照", 9, 9, [
        ["kelvin_material", "金属样品编号1/2/3", "编号"],
        ["kelvin_mode", "1匹配、2故意失配", "编号"],
        ["kelvin_length_mm", "两电位接点实际长度", "mm"],
        ["kelvin_r1_ohm", "R1", "Ω"],
        ["kelvin_r2_ohm", "R2", "Ω"],
        ["kelvin_r3_ohm", "R3", "Ω"],
        ["kelvin_r4_ohm", "R4", "Ω"],
        ["kelvin_link_ohm", "连接线r实际估计值", "Ω"],
        ["kelvin_forward_ohm", "正向标准RN总读数", "Ω"],
        ["kelvin_reverse_ohm", "反向标准RN总读数", "Ω"],
      ]),
      ...cols("三种金属五次测径", 15, 15, [
        ["wire_material", "对应样品编号1/2/3", "编号"],
        ["wire_diameter_mm", "原始测径读数", "mm"],
      ]),
    ],
    parameters: [
      param("qj_supply_v", "QJ23实际电源电压", "V"),
      param("single_supply_v", "自组电桥实际电源电压", "V"),
      param("diameter_zero_mm", "测微计实际零点读数", "mm", "0"),
      param("diameter_limit_mm", "测微计误差限", "mm", "0.004"),
    ],
  },
  {
    id: "nonlinear-elements",
    title: "非线性元件伏安特性测量",
    note: "课程9.42。白炽灯、红绿蓝LED为基础/提升组。统一电压V、电流mA，原始零/负读数保留；灯丝幂律仅使用正读数，LED用人工选择的近直线高电流段外推阈值，不把指数拟合截距当阈值。稳压/雪崩/肖特基/开关/光电三极管和应用电路为选测，未做可0行。动态电阻由实际相邻点割线估算，不外推1mA/76mA；波长仅为hc/(eUD)粗估。",
    measurements: [
      ...cols("白炽灯", 30, 5, [
        ["lamp_v", "灯两端实际电压", "V"],
        ["lamp_ma", "灯实际电流", "mA"],
      ]),
      ...cols("红绿蓝LED", 30, 12, [
        ["led_color", "1红、2绿、3蓝", "编号"],
        ["led_v", "实际电压", "V"],
        ["led_ma", "实际电流", "mA"],
        ["led_fit", "人工选直线外推段0否1是", "0/1"],
      ]),
      ...cols("选测其他元件", 0, 0, [
        ["device_kind", "1稳压2雪崩3肖特基4开关5光电三极管", "编号"],
        ["device_trace", "同元件不同光照/扫描曲线编号（正整数）", "编号"],
        ["device_v", "实际带符号电压", "V"],
        ["device_ma", "实际带符号电流", "mA"],
      ]),
      ...cols("选测应用电路实际波形", 0, 0, [
        ["application_kind", "1光电门2整流前3整流后4滤波后5稳压后", "编号"],
        ["application_time_s", "实际采样时刻", "s"],
        ["application_voltage_v", "实际输出电压", "V"],
      ]),
    ],
    parameters: [
      param("sample_rate_hz", "采用传感器采样率", "Hz", "20"),
      param("lamp_current_limit_ma", "本次灯电流量程", "mA", "2000"),
      param("led_current_limit_ma", "LED本次额定允许电流上限（按实物）", "mA"),
      param("device_current_limit_ma", "选测其他元件本次安全电流上限（未做填0）", "mA", "0"),
    ],
  },
]
