import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 3,
  maxCount = 60,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Radiation: StructuredExperiment[] = [
  {
    id: "thermal-radiation",
    title: "热辐射与红外扫描成像研究实验",
    note: "课程9.11。温度组按原表输入绝对温度K，不能直接填摄氏度；黑面、光滑面、粗糙面传感器输出为V，不是绝对辐射功率。距离组输入导轨位置并填写贴近辐射体时的距离零点，自动计算实际S与1/S²。请包含60/70/80℃附近的实际温度点以比较相对发射信号；未测点不插值。热成像原图可作为原始记录上传；若有原始扫描点，可填选测坐标/输出组，只绘实测相对电压分布，不冒充温度反演。",
    measurements: [
      c("radiation_temperature_k", "表面实测绝对温度", "K", "三种表面随温度变化", 7),
      ...[
        ["black", "黑面"],
        ["smooth", "光滑面"],
        ["rough", "粗糙面"],
      ].map(([key, label]) => c(`temperature_${key}_v`, `${label}传感器输出`, "V", "三种表面随温度变化", 7)),
      c("rail_position_m", "导轨位置示数", "m", "三种表面距离传播", 7),
      ...[
        ["black", "黑面"],
        ["smooth", "光滑面"],
        ["rough", "粗糙面"],
      ].map(([key, label]) => c(`distance_${key}_v`, `${label}传感器输出`, "V", "三种表面距离传播", 7)),
      c("scan_x_mm", "横向实际坐标", "mm", "红外扫描原始点（选测）", 0, 0, 500),
      c("scan_y_mm", "纵向实际坐标", "mm", "红外扫描原始点（选测）", 0, 0, 500),
      c("scan_voltage_v", "传感器原始输出", "V", "红外扫描原始点（选测）", 0, 0, 500),
    ],
    parameters: [
      {
        id: "temperature_distance_m",
        label: "温度扫描时探测器与辐射体的固定距离",
        unit: "m",
        minExclusive: 0,
      },
      { id: "rail_zero_m", label: "探头贴近辐射体时的导轨零点示数", unit: "m" },
      { id: "distance_temperature_c", label: "距离扫描时实际稳定表面温度", unit: "℃", initial: "80" },
      { id: "scan_temperature_c", label: "热成像样品实际设置温度（未做填0）", unit: "℃", initial: "0" },
    ],
  },
]
