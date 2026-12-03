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
export const chapter9HeatEngine: StructuredExperiment[] = [
  {
    id: "air-heat-engine",
    title: "空气热机循环与输出效率",
    note: "课程9.36。冷热端填实际℃，卡诺比用K；转速填实际rpm后除60，不能直接带入2πnM。空载不同加热条件至少5组，XY循环面积按本次坐标电压V²记录，课程标定0.288J/V²须确认；nA/ΔT只是恒定导热条件下的间接比较量，不直接冒充热效率。负载至少6组实际U/I、力矩与转速，力矩原始单位按全局1Nm/2mNm确认；效率为输出机械功率/电加热功率，不等于热端吸热的热效率。可选逐点XY一整圈数据对应空载组号，按采集顺序保留，不多圈混合；计算闭合多边形面积并给首末间距供检查，片段不能当整循环。",
    measurements: [
      ...[
        ["scan_heater_v", "空载实际加热电压", "V"],
        ["scan_hot_c", "实际热端温度", "℃"],
        ["scan_cold_c", "实际冷端温度", "℃"],
        ["scan_rpm", "实际飞轮转速", "rpm"],
        ["scan_area_v2", "本次完整XY循环实际面积", "V²"],
      ].map(([id, l, u]) => c(id, l, u, "空载不同冷热条件", 5, 5)),
      ...[
        ["load_hot_c", "负载实际热端温度", "℃"],
        ["load_cold_c", "实际冷端温度", "℃"],
        ["load_rpm", "实际飞轮转速", "rpm"],
        ["load_torque_raw", "实际力矩原始示数（按所选单位）", "原始"],
        ["load_heater_v", "同次实际加热电压", "V"],
        ["load_heater_a", "同次实际加热电流", "A"],
      ].map(([id, l, u]) => c(id, l, u, "稳定负载扫描", 6, 6)),
      c("pv_scan_index", "对应空载组行号1起", "整数", "选测完整XY循环", 0, 0, 20000),
      c("pv_x_v", "顺序采集体积X通道电压", "V", "选测完整XY循环", 0, 0, 20000),
      c("pv_y_v", "同步压强Y通道电压", "V", "选测完整XY循环", 0, 0, 20000),
    ],
    parameters: [
      {
        id: "cycle_area_j_v2",
        label: "本次XY面积标定（课程0.288）",
        unit: "J/V²",
        initial: "0.288",
        minExclusive: 0,
      },
      { id: "torque_unit", label: "力矩原始单位1Nm，2mN·m", unit: "1/2", initial: "1" },
    ],
  },
]
