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
export const chapter9Sodium: StructuredExperiment[] = [
  {
    id: "sodium-spectrum",
    title: "钠原子光谱测量与观察",
    note: "课程9.17。校准两根钠黄线须填本次采用的真实参考波长，讲义步骤588.94与正文589.00存在差异，不能默认当同一参考。测量主/锐/漫三线系的实际双重线，漫线长波为未分辨合并峰。量子亏损通过同线系相邻n的双线算术平均波长求波数差，填所查里德伯表的整数m和相邻a节点作线性插值；不能自动猜主量子数或用理论波长补点。狭缝扫描作为选测数据或附件保存，强度须同增益且逐峰扣背景。",
    measurements: [
      c("calibration_raw_nm", "两个实测校准峰原始波长", "nm", "两点波长校准", 2, 2, 2),
      c("calibration_reference_nm", "对应实际采用参考波长（注明来源）", "nm", "两点波长校准", 2, 2, 2),
      ...[
        ["doublet_id", "双线组编号", "整数"],
        ["series_code", "1主线P→3S2锐线S→3P3漫线D→3P", "编码"],
        ["upper_n", "上能级主量子数n", "整数"],
        ["short_raw_nm", "短波峰原始波长", "nm"],
        ["long_raw_nm", "长波峰原始波长（漫线合并峰）", "nm"],
        ["short_signal", "短波峰实测信号", "统一单位"],
        ["long_signal", "长波峰实测信号", "统一单位"],
        ["short_background", "短波峰实际背景", "统一单位"],
        ["long_background", "长波峰实际背景", "统一单位"],
      ].map(([id, l, u]) => c(id, l, u, "钠双重结构", 7, 3)),
      ...[
        ["defect_lower_id", "较低n双线组编号", "整数"],
        ["defect_upper_id", "同线系相邻n+1组编号", "整数"],
        ["defect_m", "所查表的有效量子数整数部分m", "整数"],
        ["defect_a_low", "表内较小a节点", ""],
        ["defect_a_high", "表内较大a节点", ""],
      ].map(([id, l, u]) => c(id, l, u, "量子亏损查表插值", 3, 1)),
      ...[
        ["slit_scan_id", "扫描组编号", "整数"],
        ["slit_width_mm", "该组实际入射狭缝宽度", "mm"],
        ["slit_wavelength_nm", "原始扫描波长", "nm"],
        ["slit_signal", "实际扫描信号", "统一单位"],
      ].map(([id, l, u]) => c(id, l, u, "狭缝影响原始扫描（选测）", 0, 0, 5000)),
    ],
    parameters: [
      { id: "rydberg_cm", label: "查表采用里德伯常数", unit: "1/cm", initial: "109737.31", minExclusive: 0 },
      { id: "pmt_voltage_v", label: "光电倍增管实际电压", unit: "V", min: 0 },
      {
        id: "intensity_mode",
        label: "统一强度定义1峰高2积分面积（不得混用）",
        unit: "编码",
        initial: "1",
        minExclusive: 0,
      },
    ],
  },
]
