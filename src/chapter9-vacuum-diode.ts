import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 3,
  maxCount = 500,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9VacuumDiode: StructuredExperiment[] = [
  {
    id: "vacuum-diode",
    title: "理想真空二极管特性研究实验",
    note: "课程 9.8。四组均按实际测量填写：伏安数据仅选空间电荷线性段拟合；五档灯丝 550/600/650/700/750 mA 各自先 lgIa–√Ua 外推零场，再做 Richardson 拟合；磁控四档 2/3/4/5 V 分别选择平台及陡降段，其延长线交点为 Ic；能量分布输入 21 点、20 个等 Is² 区间。全部阳极电流统一输入 μA，原表中的 A 单位由程序转换。拟合区间以表内从 1 开始的行号指定；图解选段必须核对曲线。讲义额定灯丝范围与步骤有冲突，请按现场教师核定条件操作，网站不把实验步骤当作供电许可。",
    measurements: [
      c("iv_voltage_v", "阳极电压 Ua", "V", "空间电荷区伏安特性", 11),
      c("iv_current_ua", "阳极电流 Ia", "μA", "空间电荷区伏安特性", 11),
      c("heat_voltage_v", "阳极电压 Ua", "V", "五档灯丝：肖特基外推", 9),
      ...[550, 600, 650, 700, 750].map((v) =>
        c(`heat_current_${v}_ua`, `灯丝 ${v} mA 的阳极电流`, "μA", "五档灯丝：肖特基外推", 9),
      ),
      c("magnetic_coil_a", "励磁电流 Is", "A", "磁控法四档阳极电压", 31, 6),
      ...[2, 3, 4, 5].map((v) =>
        c(`magnetic_current_${v}_ua`, `阳极 ${v} V 时的阳极电流`, "μA", "磁控法四档阳极电压", 31, 6),
      ),
      c("energy_coil_ma", "励磁电流 Is（等 Is² 间隔）", "mA", "零阳极电压：能量分布", 21, 21, 21),
      c("energy_current_ua", "阳极电流 IPi", "μA", "零阳极电压：能量分布", 21, 21, 21),
    ],
    parameters: [
      { id: "iv_filament_ma", label: "伏安组实际灯丝电流", unit: "mA", initial: "800", minExclusive: 0 },
      ...[
        ["iv_fit_start", "空间电荷线性段首行", "1"],
        ["iv_fit_end", "空间电荷线性段末行", "11"],
      ].map(([id, label, initial]) => ({ id, label, unit: "行号", initial, minExclusive: 0 })),
      { id: "anode_length_mm", label: "阳极有效长度 l", unit: "mm", initial: "15", minExclusive: 0 },
      { id: "anode_radius_mm", label: "阳极内半径（不是直径）", unit: "mm", initial: "4.5", minExclusive: 0 },
      {
        id: "magnetic_filament_ma",
        label: "磁控组实际灯丝电流",
        unit: "mA",
        initial: "700",
        minExclusive: 0,
      },
      {
        id: "energy_filament_ma",
        label: "零电压能量分布组实际灯丝电流",
        unit: "mA",
        initial: "750",
        minExclusive: 0,
      },
      { id: "coil_turns", label: "励磁线圈总匝数 N", unit: "匝", initial: "580", minExclusive: 0 },
      { id: "coil_half_length_mm", label: "励磁线圈半长度 l", unit: "mm", initial: "20", minExclusive: 0 },
      { id: "coil_inner_mm", label: "励磁线圈内半径", unit: "mm", initial: "22", minExclusive: 0 },
      { id: "coil_outer_mm", label: "励磁线圈外半径", unit: "mm", initial: "28", minExclusive: 0 },
      {
        id: "reference_em",
        label: "参考电子比荷绝对值",
        unit: "C/kg",
        initial: "1.75882e11",
        minExclusive: 0,
      },
      {
        id: "reference_work_ev",
        label: "钨参考逸出功（讲义）",
        unit: "eV",
        initial: "4.54",
        minExclusive: 0,
      },
      ...[2, 3, 4, 5].flatMap((v) =>
        [
          ["plateau_start", "平台首行", "1"],
          ["plateau_end", "平台末行", "3"],
          ["drop_start", "陡降首行", "8"],
          ["drop_end", "陡降末行", "12"],
        ].map(([part, label, initial]) => ({
          id: `magnetic_${v}_${part}`,
          label: `${v} V ${label}`,
          unit: "行号",
          initial,
          minExclusive: 0,
        })),
      ),
    ],
  },
]
