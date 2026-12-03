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
export const chapter9LiquidCrystal: StructuredExperiment[] = [
  {
    id: "liquid-crystal",
    title: "液晶电光效应综合实验",
    note: "课程9.24常白TN。电压0–6V扫描每点三次相对透过率，按已校准100%定义90%阈值、10%关断，唯一下降交叉用分段线性插值，多重交叉或未跨越时明确未确定，不强制平滑。响应填同一光功率波形10/90%实际时刻ms，上升/下降按光强方向而非驱动电压边沿命名。水平/垂直视角分别测0V开通和2V关断，Tmin=0时只标无法量化，不报无穷大。矩阵可记录实际核对的像素行列/状态（1亮0暗），未记录单元不自动补全；真实图像附后。",
    measurements: [
      c("eo_voltage_v", "实际驱动电压", "V", "电光特性三次", 15, 5),
      ...Array.from({ length: 3 }, (_, i) =>
        c(`eo_transmission_${i + 1}`, `相对透过率第${i + 1}次`, "%", "电光特性三次", 15, 5),
      ),
      ...[
        ["rise_t10_ms", "光强上升10%实际时刻"],
        ["rise_t90_ms", "光强上升90%实际时刻"],
        ["fall_t90_ms", "光强下降90%实际时刻"],
        ["fall_t10_ms", "光强下降10%实际时刻"],
      ].map(([id, l]) => c(id, l, "ms", "光响应实测游标", 3)),
      ...["horizontal", "vertical"].flatMap((key) => [
        c(
          key + "_angle_deg",
          (key === "horizontal" ? "水平" : "垂直") + "实际视角（保留正负）",
          "°",
          key + "视角",
          31,
          5,
        ),
        c(key + "_open_pct", "0V开通相对透过率", "%", key + "视角", 31, 5),
        c(key + "_closed_pct", "2V关断相对透过率", "%", key + "视角", 31, 5),
      ]),
      c("matrix_row", "实际核对像素行", "1–16", "选测矩阵记录", 0, 0, 256),
      c("matrix_column", "实际核对像素列", "1–16", "选测矩阵记录", 0, 0, 256),
      c("matrix_state", "本次实际观察1亮0暗", "0/1", "选测矩阵记录", 0, 0, 256),
    ],
    parameters: [
      {
        id: "response_voltage_v",
        label: "时间响应实际驱动电压",
        unit: "V",
        initial: "2.20",
        minExclusive: 0,
      },
      { id: "response_low_mv", label: "响应光功率信号实际低平台", unit: "mV" },
      { id: "response_high_mv", label: "响应光功率信号实际高平台", unit: "mV" },
      { id: "matrix_voltage_v", label: "实际动态显示电压（未做矩阵填0）", unit: "V", initial: "0", min: 0 },
    ],
  },
]
