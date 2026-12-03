import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 1000,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Bridge: StructuredExperiment[] = [
  {
    id: "bridge-vibration",
    title: "桥梁振动测量实验",
    note: "课程9.18。基本结构编号1矩形2三角3小沃伦4垂直沃伦5完整沃伦6普拉特，杆件编号须与实际照片对应；保留三次有符号静力读数和实际量程。复杂桥自由振动每个工况/人工匹配模态至少六传感器，每传感器三次独立敲击频率；Capstone输出FFT可作为选测原始谱输入，软件不把最大峰自动称基频。工况编号在自由、受迫和节点表中一致；同工况的附加质量/位置/激励方式须一致，不同模态仍需人工依据实际振型匹配。受迫幅值是力传感器响应，不能当位移振型。",
    measurements: [
      ...[
        ["static_structure", "基本结构编号1–6", "编码"],
        ["static_member", "实际杆件编号", "整数"],
        ["static_mass_kg", "实际挂载总质量", "kg"],
        ["static_range_n", "该通道实际量程", "N"],
        ["static_force_1_n", "第一次有符号读数", "N"],
        ["static_force_2_n", "第二次有符号读数", "N"],
        ["static_force_3_n", "第三次有符号读数", "N"],
      ].map(([id, l, u]) => c(id, l, u, "基本结构静力三次测量", 16, 2)),
      ...[
        ["free_condition", "实际复杂桥工况编号", "整数"],
        ["free_mode", "人工匹配模态编号", "整数"],
        ["free_sensor", "传感器编号1–6（6为驱动力100N）", "编码"],
        ["free_excitation", "激励1对称2反对称3其他", "编码"],
        ["free_mass_kg", "附加质量（无则0）", "kg"],
        ["free_position_mm", "附加质量位置（无则0，见实际坐标图）", "mm"],
        ["free_frequency_1_hz", "第1次敲击FFT峰位", "Hz"],
        ["free_frequency_2_hz", "第2次敲击FFT峰位", "Hz"],
        ["free_frequency_3_hz", "第3次敲击FFT峰位", "Hz"],
      ].map(([id, l, u]) => c(id, l, u, "复杂桥自由振动", 18, 6)),
      ...[
        ["forced_condition", "对应工况编号", "整数"],
        ["forced_mode", "对应人工匹配模态编号", "整数"],
        ["forced_sensor", "传感器编号1–6", "编码"],
        ["forced_frequency_hz", "实际驱动频率", "Hz"],
        ["forced_drive_v", "实际信号源幅值（统一定义）", "V"],
        ["forced_response_n", "实际传感器力响应幅值（非位移）", "N"],
      ].map(([id, l, u]) => c(id, l, u, "复杂桥受迫振动", 12, 6)),
      ...[
        ["fft_scan", "FFT谱编号", "整数"],
        ["fft_condition", "对应工况编号", "整数"],
        ["fft_sensor", "对应传感器1–6", "编码"],
        ["fft_frequency_hz", "Capstone实际导出频率", "Hz"],
        ["fft_amplitude", "原始FFT幅值（单位见附件）", "统一单位"],
      ].map(([id, l, u]) => c(id, l, u, "Capstone原始FFT（选测）", 0, 0, 10000)),
      ...[
        ["node_condition", "对应工况编号", "整数"],
        ["node_mode", "对应模态编号", "整数"],
        ["node_x_mm", "实际观察位置横坐标", "mm"],
        ["node_y_mm", "实际观察位置纵坐标", "mm"],
        ["node_kind", "1节点2腹点", "编码"],
      ].map(([id, l, u]) => c(id, l, u, "实际节点腹点观察（选填坐标）", 0, 0)),
    ],
    parameters: [
      { id: "sample_rate_hz", label: "实际采样率", unit: "Hz", initial: "70", minExclusive: 0 },
      { id: "tension_sign", label: "实际标定受拉为正填1，为负填−1", unit: "编码", initial: "1" },
      {
        id: "reference_condition",
        label: "用于对比的基准工况编号",
        unit: "整数",
        initial: "1",
        minExclusive: 0,
      },
    ],
  },
]
