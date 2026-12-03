import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 100,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Density: StructuredExperiment[] = [
  {
    id: "mass-density",
    title: "气体、液体和固体质量与密度测量",
    note: "课程9.32含气瓶与固液两份讲义。真空表是相对当地大气的负表压MPa，绝对压强=当地大气+表压；大瓶几何量各独立重复，小瓶容积查本瓶编号实际表。两瓶须含表压0时真实总质量，不能把残余真空质量当空瓶质量。气体拟合表压Pa对总质量kg；温度用273.15K，空气摩尔质量按课程28.8g/mol。固液校准按F对U回归，灵敏度为其倒数；各重新调零后的实际零点分别填入，不能套同一个截距。规则三柱材质1铝2黄铜3钢，几何每种至少3次；不规则水浸两材质2/3，需完全浸没不碰底且无气泡。密度比中共同标定斜率会抵消，不重复加入斜率误差。",
    measurements: [
      ...[
        ["large_diameter_mm", "大瓶外径D"],
        ["large_height_mm", "大瓶总高L"],
        ["large_wall_mm", "大瓶侧壁厚δ0"],
        ["large_top_mm", "大瓶上板厚δ1"],
        ["large_bottom_mm", "大瓶下板厚δ2"],
      ].map(([id, l]) => c(id, l, "mm", id, 3, 3)),
      ...["large", "small"].flatMap((key) => [
        c(key + "_gauge_mpa", (key === "large" ? "大瓶" : "小瓶") + "实际负表压", "MPa", key + "气瓶", 6, 3),
        c(key + "_total_g", "瓶与剩余空气实际总质量", "g", key + "气瓶", 6, 3),
      ]),
      c("cal_mass_g", "传感器实际标准砝码质量", "g", "力敏定标", 6, 3),
      c("cal_voltage_mv", "实际定标输出电压", "mV", "力敏定标", 6, 3),
      c("regular_material", "规则柱材质代码1/2/3", "整数", "规则柱质量", 3, 3, 3),
      c("regular_air_mv", "该柱空气中实际输出", "mV", "规则柱质量", 3, 3, 3),
      c("geometry_material", "几何测量对应材质代码1/2/3", "整数", "规则柱几何", 9, 9),
      c("geometry_diameter_mm", "柱实际直径", "mm", "规则柱几何", 9, 9),
      c("geometry_height_mm", "柱实际高度", "mm", "规则柱几何", 9, 9),
      c("hydro_material", "不规则固体材质2黄铜3钢", "整数", "水与待测液体静力称衡", 2, 2),
      c("hydro_air_mv", "同一固体空气中实际输出", "mV", "水与待测液体静力称衡", 2, 2),
      c("hydro_water_mv", "完全浸水实际输出", "mV", "水与待测液体静力称衡", 2, 2),
      c("hydro_liquid_mv", "同一固体完全浸未知液体实际输出", "mV", "水与待测液体静力称衡", 2, 2),
    ],
    parameters: [
      ...(
        [
          ["gas_start_c", "气体实验开始温度", "℃", null],
          ["gas_end_c", "气体实验结束温度", "℃", null],
          ["ambient_pa", "当地实际大气绝对压强", "Pa", null],
          ["small_volume_ml", "按小瓶编号查得容积", "mL", null],
          ["small_volume_u_ml", "小瓶容积标准不确定度（未评估填0）", "mL", "0"],
          ["caliper_delta_mm", "卡尺读数误差限（按矩形）", "mm", null],
          ["temperature_delta_c", "温度计误差限（按矩形）", "℃", null],
          ["air_molar_g_mol", "采用空气摩尔质量", "g/mol", "28.8"],
          ["gas_standard_mode", "空气标准态1讲义简化2含气压湿度近似", "1/2", "1"],
          ["relative_humidity_pct", "实际相对湿度（简化未测填0）", "%", "0"],
          ["saturation_vapor_pa", "本次温度饱和水汽压（简化未测填0）", "Pa", "0"],
          ["gravity_m_s2", "本次采用重力加速度", "m/s²", "9.794"],
          ["water_density_kg_m3", "实际水温查得水密度", "kg/m³", null],
          ["water_density_u_kg_m3", "水密度标准不确定度（未评估填0）", "kg/m³", "0"],
          ["water_temperature_c", "稳定水温", "℃", null],
          ["work_start_v", "传感器开始工作电压", "V", null],
          ["work_end_v", "传感器结束工作电压", "V", null],
          ["air_zero_mv", "空气称量实际重新调零后零点", "mV", null],
          ["water_zero_mv", "水浸称量实际重新调零后零点", "mV", null],
          ["liquid_zero_mv", "未知液体实际重新调零后零点", "mV", null],
          ["voltage_delta_mv", "输出电压误差限（每个读数及独立零点，矩形）", "mV", null],
        ] as const
      ).map(([id, label, unit, initial]) => ({
        id,
        label,
        unit,
        ...(initial ? { initial } : {}),
        ...([
          "ambient_pa",
          "small_volume_ml",
          "air_molar_g_mol",
          "gravity_m_s2",
          "water_density_kg_m3",
        ].includes(id)
          ? { minExclusive: 0 }
          : {}),
      })),
    ],
  },
]
