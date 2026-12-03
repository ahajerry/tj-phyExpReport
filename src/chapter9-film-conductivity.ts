import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 3,
  maxCount = 1000,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Film: StructuredExperiment[] = [
  {
    id: "film-conductivity",
    title: "薄膜电导率测量实验",
    note: "课程9.12。样品编号连接几何表与四探针伏安表，每种样品至少8个电压/电流点。材料编码1硅、2铜膜、3其他（实际名称见原始记录）；至少记录同材料不同尺寸两片、铜膜及硅片五点均匀性。方法1半无限体、2有限厚度修正、3等距薄片近似；C填探头实际标定值cm，G及D须查课程附录并记录来源，不能直接把6.28当作cm默认值。绝缘体U-I按类型1体电流、2表面电流及温度分组；实际档位至少3点拟合，体电阻率至少3温度。选测高阻计原表读数严格按MΩ、倍率和电压系数换算。",
    measurements: [
      ...[
        ["sample_id", "样品编号", "整数"],
        ["material_code", "材料编码1硅2铜3其他", "编码"],
        ["sample_size_mm", "尺寸（圆片直径或比较边长，形状位置另记）", "mm"],
        ["method_code", "方法1体2有限厚度3薄片近似", "编码"],
        ["probe_spacing_mm", "平均等距探针间距S", "mm"],
        ["thickness_um", "厚度W（半无限体可填0）", "μm"],
        ["probe_c_cm", "探头实际标定C（方法3未使用可填0）", "cm"],
        ["thickness_g", "查表厚度修正G（方法1/3填1）", ""],
        ["shape_d", "形状/测量位置修正D（半无限体填1）", ""],
      ].map(([id, label, unit]) => c(id, label, unit, "样品与实际修正系数", 3, 3, 30)),
      c("iv_sample_id", "对应样品编号", "整数", "四探针原始伏安记录", 24, 24),
      c("iv_current_ma", "外探针电流", "mA", "四探针原始伏安记录", 24, 24),
      c("iv_voltage_mv", "内探针电压", "mV", "四探针原始伏安记录", 24, 24),
      c("uniform_x_mm", "五点相对样品中心横坐标", "mm", "大硅片五点均匀性", 5, 5, 5),
      c("uniform_y_mm", "五点相对样品中心纵坐标", "mm", "大硅片五点均匀性", 5, 5, 5),
      c("uniform_current_ma", "五点外探针电流", "mA", "大硅片五点均匀性", 5, 5, 5),
      c("uniform_voltage_mv", "五点内探针电压", "mV", "大硅片五点均匀性", 5, 5, 5),
      c("insulator_kind", "1体电流2表面电流", "编码", "绝缘体伏安与温度特性", 20, 12),
      c("insulator_temperature_c", "实际稳定温度", "℃", "绝缘体伏安与温度特性", 20, 12),
      c("insulator_voltage_v", "实际施加电压", "V", "绝缘体伏安与温度特性", 20, 12),
      c("insulator_current_pa", "实际电流（正向接线）", "pA", "绝缘体伏安与温度特性", 20, 12),
      ...[
        ["meter_kind", "1体电阻2表面电阻", "编码"],
        ["meter_temperature_c", "实际温度", "℃"],
        ["meter_voltage_v", "测试电压档10/100/250/500/1000", "V"],
        ["meter_reading_mohm", "原表盘兆欧读数", "MΩ"],
        ["meter_multiplier", "倍率开关值", "倍"],
      ].map(([id, label, unit]) => c(id, label, unit, "高阻计表盘换算（选测）", 0, 0)),
    ],
    parameters: [
      { id: "uniform_sample_id", label: "用于五点均匀性的大硅片样品编号", unit: "整数", minExclusive: 0 },
      { id: "electrode_diameter_cm", label: "绝缘体保护电极直径D", unit: "cm", minExclusive: 0 },
      { id: "electrode_gap_cm", label: "环电极与保护电极间距g", unit: "cm", initial: "0.2", minExclusive: 0 },
      { id: "insulator_thickness_um", label: "绝缘体/氧化铝膜厚度t", unit: "μm", minExclusive: 0 },
      { id: "electrode_b", label: "有效面积系数B（薄膜取0，块材按g/t查表）", unit: "", initial: "0", min: 0 },
    ],
  },
]
