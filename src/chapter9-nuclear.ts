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
export const chapter9Nuclear: StructuredExperiment[] = [
  {
    id: "alpha-energy-loss",
    title: "半导体探测器与α粒子能损实验",
    note: "课程9.23虚实结合核物理。记录模拟器/谱仪实际输出，不把计算样本当现场谱。偏压10–120V，最佳值由峰位平台和分辨率共同判断后填入，系统不自动选择。三种刻度源须实际峰位、FWHM和对应已知能量；拟合E=Gd+E0，不能混淆倒向回归。未知源候选代码1=238U、2=210Po、3=252Cf、4=241Am、5=239Pu、6=244Cm；只对实际选择的参考谱线算百分差，不按单峰最近值宣布核素身份。铝箔含0片与1–7片，计算入射能量/平均能量近似及10keV小步积分三种厚度；选测Mylar须另填实测密度，组未做显式零行。保留原谱、ROI、仪器设置和寻峰截图作为附件。",
    measurements: [
      c("bias_voltage_v", "实际探测器偏压", "V", "偏压选择", 12, 3),
      c("bias_peak_channel", "同一241Am峰的实际峰位", "道", "偏压选择", 12, 3),
      c("bias_fwhm_channel", "同一峰实际半高全宽", "道", "偏压选择", 12, 3),
      c("cal_peak_channel", "刻度峰实际峰位d", "道", "三源刻度", 3, 3, 20),
      c("cal_fwhm_channel", "刻度峰实际FWHM", "道", "三源刻度", 3, 3, 20),
      c("cal_energy_kev", "所选刻度线已知能量", "keV", "三源刻度", 3, 3, 20),
      c("unknown_peak_channel", "未知源实际峰位", "道", "未知源", 1),
      c("unknown_fwhm_channel", "未知源实际FWHM", "道", "未知源", 1),
      c("unknown_candidate_code", "人工比较后的候选核素代码", "1–6", "未知源", 1),
      c("unknown_reference_kev", "该候选所比较的参考谱线能量", "keV", "未知源", 1),
      c("al_layers", "铝箔累计片数（含0）", "整数", "铝箔能损", 8, 4, 30),
      c("al_peak_channel", "实际全能峰峰位", "道", "铝箔能损", 8, 4, 30),
      c("al_fwhm_channel", "实际FWHM", "道", "铝箔能损", 8, 4, 30),
      c("mylar_layers", "Mylar累计片数（含0）", "整数", "选测Mylar", 0, 0, 30),
      c("mylar_peak_channel", "实际全能峰峰位", "道", "选测Mylar", 0, 0, 30),
      c("mylar_fwhm_channel", "实际FWHM", "道", "选测Mylar", 0, 0, 30),
    ],
    parameters: [
      { id: "selected_bias_v", label: "综合峰位平台/分辨率选定的实际偏压", unit: "V", minExclusive: 0 },
      { id: "al_density_g_cm3", label: "铝密度（讲义2.7）", unit: "g/cm³", initial: "2.7", minExclusive: 0 },
      { id: "al_molar_g_mol", label: "铝摩尔质量（讲义27）", unit: "g/mol", initial: "27", minExclusive: 0 },
      {
        id: "mylar_density_g_cm3",
        label: "Mylar本次采用密度（未做选测填0）",
        unit: "g/cm³",
        initial: "0",
        min: 0,
      },
    ],
  },
]
