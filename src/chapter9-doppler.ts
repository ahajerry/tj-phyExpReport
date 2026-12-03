import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count: number,
  minCount = 1,
  maxCount = 500,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Doppler: StructuredExperiment[] = [
  {
    id: "doppler",
    title: "多普勒效应综合实验",
    note: "课程9.33四部分。速度正方向为朝向声源；基础直射与反射各记录光电门速度m/s和接收频率Hz，不能混用kHz。保留原始自由落体、简谐和四组以上不同砝码的牛顿实验频率/时刻；拟合选用列0/1只控制所选连续区间，未选点仍保存绘图，不自动丢首末点。反射模式1课程低速近似，2精确式；后续换速度可选温度声速、直射测得声速或反射测得声速，避免按已知g倒推声速再声称独立测g。简谐峰填同一相位频率最大值实际时刻与累计周期编号。牛顿布局1竖直直射必须4个不同m；2水平直射/3水平反射选测需各4个m，所有同试次设置与质量须一致。",
    measurements: [
      ...[
        ["direct", "水平红外直射"],
        ["reflection", "水平反射"],
      ].flatMap(([key, label]) => [
        c(key + "_velocity_m_s", label + "光电门实际有符号速度", "m/s", label, 5, 3),
        c(key + "_frequency_hz", "同时实际接收频率", "Hz", label, 5, 3),
      ]),
      c("fall_time_s", "自由落体实际采样时刻", "s", "自由落体", 9, 3),
      c("fall_frequency_hz", "实际接收频率", "Hz", "自由落体", 9, 3),
      c("fall_use", "本次拟合选用1/0", "0/1", "自由落体", 9, 3),
      c("spring_time_s", "简谐实际采样时刻", "s", "简谐原始序列", 30, 5, 1500),
      c("spring_frequency_hz", "实际接收频率", "Hz", "简谐原始序列", 30, 5, 1500),
      c("spring_peak_cycle", "同一相位频率最大值累计周期号", "整数", "简谐同相位峰", 3, 2),
      c("spring_peak_time_s", "该最大值实际时刻", "s", "简谐同相位峰", 3, 2),
      c("newton_trial", "实际试次编号（每布局唯一）", "整数", "牛顿各试次原始频率", 20, 12, 5000),
      c("newton_layout", "布局1竖直2水平直射3水平反射", "整数", "牛顿各试次原始频率", 20, 12, 5000),
      c("newton_mass_kg", "该试次实际砝码+托质量m", "kg", "牛顿各试次原始频率", 20, 12, 5000),
      c("newton_time_s", "该试次实际采样时刻", "s", "牛顿各试次原始频率", 20, 12, 5000),
      c("newton_frequency_hz", "该时刻实际接收频率", "Hz", "牛顿各试次原始频率", 20, 12, 5000),
      c("newton_use", "该试次拟合选用1/0", "0/1", "牛顿各试次原始频率", 20, 12, 5000),
    ],
    parameters: [
      ...(
        [
          ["source_hz", "本次开机调谐实际声源f0", "Hz", null],
          ["temperature_c", "实际室温", "℃", null],
          ["reference_g", "本次独立重力加速度参考", "m/s²", "9.794"],
          ["velocity_sound_mode", "换速度声速来源1温度理论2直射3反射", "1/2/3", "1"],
          ["reflection_model", "反射换算1课程低速近似2精确", "1/2", "1"],
          ["spring_added_kg", "静态加挂砝码质量", "kg", null],
          ["spring_extension_m", "加挂后实际伸长增量", "m", null],
          ["spring_oscillator_kg", "实际振动落锤组件质量", "kg", null],
          ["vertical_M_kg", "竖直落锤实际质量M", "kg", null],
          ["horizontal_direct_M_kg", "水平直射小车+IR组件M（未做填0）", "kg", "0"],
          ["horizontal_reflect_M_kg", "水平反射小车+白屏M（未做填0）", "kg", "0"],
          ["vertical_friction", "竖直采用滑轮摩擦C（课程0.07）", "", "0.07"],
          ["horizontal_friction", "水平采用滑轮摩擦C（须本次确认）", "", "0.07"],
          ["pulley_equivalent_kg", "本次大滑轮等效质量J/R²（课程0.0264）", "kg", "0.0264"],
          ["horizontal_angle_deg", "导轨沿运动方向下倾为正（未做填0）", "°", "0"],
        ] as const
      ).map(([id, label, unit, initial]) => ({
        id,
        label,
        unit,
        ...(initial ? { initial } : {}),
        ...([
          "source_hz",
          "reference_g",
          "spring_added_kg",
          "spring_extension_m",
          "spring_oscillator_kg",
          "vertical_M_kg",
        ].includes(id)
          ? { minExclusive: 0 }
          : {}),
      })),
    ],
  },
]
