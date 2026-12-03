import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 3,
  maxCount = 200,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Microwave: StructuredExperiment[] = [
  {
    id: "microwave-spectrometer",
    title: "微波分光计实验",
    note: "课程9.22五部分。反射角填相对法线的正角度；单缝两侧填相对中央零位的正角度幅值和原始电流，第一极小须从实测曲线识别后另填，不自动将最低采样点认作零点。偏振保留实测暗电流及带截距cos²拟合。迈克尔逊两行分别连续同类极小/极大，按采集顺序且数量为偶数≥6，以半段逐差而非混用极大极小。布拉格角采用相对晶面法线的入射角β，公式2d cosβ=kλ；晶面代码1=(100)、2=(110)、3=(111)，基础须包含(100)，拓展可追加其余晶面。参考波长填本台实际参考值，默认不替代测量。",
    measurements: [
      c("reflection_incidence_deg", "实际入射角（相对法线）", "°", "反射", 3),
      c("reflection_left_deg", "左侧最大电流反射角幅值", "°", "反射", 3),
      c("reflection_right_deg", "右侧最大电流反射角幅值", "°", "反射", 3),
      ...[
        ["slit_angle_deg", "离中央零位的角度幅值", "°"],
        ["slit_left_ua", "左侧实际表头电流", "μA"],
        ["slit_right_ua", "右侧实际表头电流", "μA"],
      ].map(([id, l, u]) => c(id, l, u, "单缝强度扫描", 28, 5, 1000)),
      c("polar_angle_deg", "接收器实际偏振角", "°", "偏振", 19),
      c("polar_current_ua", "实际表头电流", "μA", "偏振", 19),
      c("michelson_min_mm", "连续极小位置读数", "mm", "迈克尔逊极小", 6, 6, 100),
      c("michelson_max_mm", "连续极大位置读数", "mm", "迈克尔逊极大", 6, 6, 100),
      c("bragg_plane", "晶面代码1/2/3", "整数", "晶体扫描", 41, 5, 1000),
      c("bragg_normal_deg", "入射线相对晶面法线角β", "°", "晶体扫描", 41, 5, 1000),
      c("bragg_current_ua", "实际表头电流", "μA", "晶体扫描", 41, 5, 1000),
      c("bragg_peak_plane", "已辨识峰晶面代码", "整数", "布拉格峰", 1, 1, 20),
      c("bragg_peak_normal_deg", "已辨识峰的法线入射角β", "°", "布拉格峰", 1, 1, 20),
      c("bragg_peak_order", "已辨识衍射级数k", "整数", "布拉格峰", 1, 1, 20),
    ],
    parameters: [
      { id: "slit_width_mm", label: "实测单缝宽a", unit: "mm", initial: "40", minExclusive: 0 },
      { id: "slit_left_min_deg", label: "左第一极小的实际角度幅值", unit: "°", minExclusive: 0 },
      { id: "slit_right_min_deg", label: "右第一极小的实际角度幅值", unit: "°", minExclusive: 0 },
      {
        id: "polar_dark_ua",
        label: "实测暗电流（未独立测量按简化填0并说明）",
        unit: "μA",
        initial: "0",
        min: 0,
      },
      { id: "lattice_constant_mm", label: "模拟简单立方金属球点阵实测间距a", unit: "mm", minExclusive: 0 },
      { id: "reference_wavelength_mm", label: "本台微波源实际参考波长", unit: "mm", minExclusive: 0 },
    ],
  },
]
