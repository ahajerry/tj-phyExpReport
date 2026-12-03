import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 200,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Infrared: StructuredExperiment[] = [
  {
    id: "infrared-spectrum",
    title: "红外光谱物质鉴定与薄膜折射率",
    note: "课程9.29两部分。原始谱样品代码1未知定性样品、2薄PP、3厚PP、4PE，每种至少5个实际波数点，可升序或仪器常用降序；模式1透过率百分数、2吸光度，同一样品模式一致。原谱保留，非正透过率不截为小数推算吸光度。定性逐峰填实际峰位与人工选定参考线，不自动输出化合物身份；峰归属、谱库候选与匹配分数用实际原始表/截图说明。薄膜填同类透射干涉极大之间的波数与完整间隔数x，x等于中间同类极大数+1，不能将极大/极小混用。PP示例厚度原图7.8μm及13.6μm，均须按本次薄膜确认；PE实际厚度必填。结果为区间有效折射率，色散时约对应群折射率，不能无条件声称单点相折射率。",
    measurements: [
      c("spectrum_sample", "原始谱样品代码1–4", "整数", "实际原始谱", 24, 20, 20000),
      c("spectrum_wavenumber_cm", "实际波数", "cm⁻¹", "实际原始谱", 24, 20, 20000),
      c("spectrum_mode", "模式1透过率% 2吸光度", "1/2", "实际原始谱", 24, 20, 20000),
      c("spectrum_value", "该模式原始谱纵坐标", "%或A", "实际原始谱", 24, 20, 20000),
      c("peak_wavenumber_cm", "定性样品实际吸收峰位置", "cm⁻¹", "定性峰比较", 5),
      c("peak_reference_cm", "人工选择的参考吸收位置（附归属与来源）", "cm⁻¹", "定性峰比较", 5),
      c("fringe_sample", "薄膜样品代码2/3/4", "整数", "同类极大间隔", 9, 3, 1000),
      c("fringe_low_cm", "低波数端实际透射极大", "cm⁻¹", "同类极大间隔", 9, 3, 1000),
      c("fringe_high_cm", "高波数端实际透射极大", "cm⁻¹", "同类极大间隔", 9, 3, 1000),
      c("fringe_order_intervals", "两端间完整同类极大间隔数x", "整数", "同类极大间隔", 9, 3, 1000),
    ],
    parameters: [
      {
        id: "pp_thin_um",
        label: "本次薄PP实际厚度（讲义示例7.8）",
        unit: "μm",
        initial: "7.8",
        minExclusive: 0,
      },
      {
        id: "pp_thick_um",
        label: "本次厚PP实际厚度（讲义示例13.6）",
        unit: "μm",
        initial: "13.6",
        minExclusive: 0,
      },
      { id: "pe_thickness_um", label: "本次PE实际厚度", unit: "μm", minExclusive: 0 },
      { id: "scan_count", label: "本次实际扫描次数（讲义32）", unit: "整数", initial: "32", minExclusive: 0 },
      { id: "resolution_cm", label: "本次实际分辨率（讲义4）", unit: "cm⁻¹", initial: "4", minExclusive: 0 },
      { id: "sample_mass_mg", label: "压片实际待测样品质量（非压片法填0并说明）", unit: "mg", min: 0 },
      { id: "kbr_mass_mg", label: "压片实际KBr质量（非压片法填0并说明）", unit: "mg", min: 0 },
    ],
  },
]
