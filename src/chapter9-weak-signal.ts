import type { MeasurementSpec, StructuredExperiment } from "./structured-experiments.ts"

const c = (
  id: string,
  label: string,
  unit: string,
  group: string,
  count = 10,
  minCount = 3,
  maxCount = 200,
): MeasurementSpec => ({ id, label, unit, group, count, minCount, maxCount })
export const chapter9Weak: StructuredExperiment[] = [
  {
    id: "weak-signal",
    title: "微弱信号检测与锁相放大器",
    note: "课程9.15，五组实验均保留。所有幅值按有效值输入；保留相位和正交分量符号。方波输入实际TTL峰峰值V及衰减dB；手动四线阻抗用同参考相位的被测件/标准电阻X、Y，自动法填实际程序导出实部/虚部，不伪造原始电压。热噪声每组至少1001个X原始采样（nV）可用JSON导入，全部参与总体均方差；50Ω组作仪器本底近似，不把负扣除量截为零。完整采样保留在下载源码data.json，PDF给统计和直方图。",
    measurements: [
      ...[
        ["signal_input_mv", "待测正弦波已衰减实际值", "mVrms"],
        ["signal_noise_mv", "叠加噪声有效值", "mVrms"],
        ["signal_lockin_mv", "锁相测得R", "mVrms"],
        ["signal_phase_deg", "锁相测得相位θ", "°"],
        ["signal_scope_mv", "示波器实测有效值", "mVrms"],
      ].map(([id, l, u]) => c(id, l, u, "强噪声提取", 5, 5)),
      c("harmonic_order", "谐波奇数阶n", "整数", "方波谐波", 7, 7),
      c("harmonic_r_uv", "实测谐波R（原表测量列mV需先乘1000）", "μVrms", "方波谐波", 7, 7),
      ...["manual_r", "manual_c"].flatMap((k, i) =>
        [
          ["frequency_hz", "测量频率", "Hz"],
          ["dut_x_mv", "被测件X", "mV"],
          ["dut_y_mv", "被测件Y", "mV"],
          ["standard_x_mv", "标准电阻X", "mV"],
          ["standard_y_mv", "标准电阻Y", "mV"],
        ].map(([id, l, u]) => c(k + "_" + id, l, u, ["四线手动电阻", "四线手动电容"][i])),
      ),
      ...["auto_r", "auto_c"].flatMap((k, i) =>
        [
          ["frequency_hz", "测量频率", "Hz"],
          ["real_ohm", "程序实际实部", "Ω"],
          ["imag_ohm", "程序实际虚部（保留符号）", "Ω"],
        ].map(([id, l, u]) => c(k + "_" + id, l, u, ["四线自动电阻", "四线自动电容"][i])),
      ),
      c("varactor_bias_v", "反向偏置电压幅值（零及正）", "V", "变容二极管", 10),
      c("varactor_r_mv", "实测R", "mVrms", "变容二极管", 10),
      ...["50", "1k", "10k", "100k"].map((k) =>
        c(
          "noise_" + k + "_x_nv",
          k + "Ω电阻X原始采样（不是Noise谱密度读数）",
          "nV",
          k + "Ω噪声采样",
          1001,
          1001,
          20000,
        ),
      ),
    ],
    parameters: [
      ...(
        [
          ["signal_frequency_hz", "强噪声实验实际频率", "Hz", "1000"],
          ["signal_tc_s", "强噪声实验时间常数", "s", "1"],
          ["signal_slope_db", "强噪声低通陡降6/12/18/24", "dB/oct", "24"],
          ["ttl_vpp_v", "谐波实验实际TTL峰峰值", "Vpp", "5"],
          ["attenuation_db", "方波实际电压衰减（正dB）", "dB", "80"],
          ["standard_r_ohm", "四线标准电阻Rs", "Ω", "10"],
          ["reference_r_ohm", "待测电阻参考值", "Ω", null],
          ["reference_c_nf", "待测电容参考值", "nF", null],
          ["varactor_input_mv", "变容二极管激励有效值", "mVrms", "10"],
          ["varactor_c0_nf", "变容测量标准电容C0", "nF", "6.8"],
          ["varactor_frequency_hz", "变容测量实际频率", "Hz", "10000"],
          ["noise_temperature_k", "热噪声实测绝对温度", "K", null],
          ["noise_tc_s", "噪声时间常数", "s", "1"],
          ["noise_slope_db", "噪声低通陡降6/12/18/24", "dB/oct", "24"],
          ["noise_sample_interval_s", "各组实际等间隔采样间隔", "s", "0.05"],
        ] as const
      ).map(([id, label, unit, initial]) => ({
        id,
        label,
        unit,
        ...(initial ? { initial } : {}),
        ...(id === "attenuation_db" ? { min: 0 } : { minExclusive: 0 }),
      })),
    ],
  },
]
