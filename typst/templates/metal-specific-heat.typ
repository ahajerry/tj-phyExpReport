#import "base.typ": *
#import "charts.typ": *

// Permit long original decimal strings to wrap inside their own table cell.
#let reading(key, i) = text(report.fields.at(ix(key, i), default: "").clusters().join("\u{200b}"))
#let result(key) = {
  let raw = report.fields.at(key, default: "")
  let parts = raw.split(regex("[eE]"))
  if parts.len() == 2 { $#text(parts.at(0)) times 10^(#text(str(int(parts.at(1)))))$ }
  else { text(raw) }
}

#show: report-layout
#cover()

#section[实验目的]
学习计算机实时测量与温度采样，用混合法测金属比热容，掌握冷却曲线的等面积散热修正。
#section[实验原理]
初温 $T_1$ 的金属块置于热水中，热平衡满足 $m C (T_3-T_1)=(m_1 C_w+m_2 C_2)(T_2-T_3)$。其中 $m_1$ 为水质量，$m_2$ 为内筒含搅拌器质量。$T_2$、$T_3$ 使用散热修正后的温度；直接使用混合起止温度会引入散热误差。

在混合开始 $t_a$ 前与结束 $t_b$ 后分别拟合冷却直线 $B(t)$、$A(t)$，对混合区间的实测折线 $T(t)$ 用梯形积分。求区间内的 $t_G$ 使
$ integral_(t_a)^(t_G) B(t) dif t + integral_(t_G)^(t_b) A(t) dif t = integral_(t_a)^(t_b) T(t) dif t $。
此条件等价于讲义的等面积补偿，取 $T_2=B(t_G)$、$T_3=A(t_G)$。使用区间两侧全部冷却点进行带截距拟合，不改变原始测量记录。
#section[实验仪器]
PASCO 550 通用接口、四通道温度传感器 PS-2143、量热器、电子天平、系线铜或铝试样及铁架台。称量单位 g，比热容采用 J/(g·K)。
#section[实验内容]
先测量金属室温，再测热水冷却曲线，投入金属块并轻轻牵动使水温均匀，继续记录混合后冷却曲线。避免手抓金属块、碰触探头或溅失水，擦干量热器外表以减小蒸发影响。称量内筒、水与金属块的总质量，选择混合区间并检查两侧拟合。不同金属分别处理。
#section[数据记录与处理]
#report-table(size: 8*tpt, inset: 3*tpt,
 header: ([参数], [数值], [单位], [参数], [数值], [单位]),rows: (
 ([内筒质量],f("container_mass_g"),[g],[金属质量],f("metal_mass_g"),[g]),
 ([总质量],f("total_mass_g"),[g],[水质量（差量）],f("water_mass_g"),[g]),
 ([金属初温],f("metal_initial_c"),[°C],[混合开始],f("mix_start_s"),[s]),
 ([水比热容],f("water_heat_j_gk"),[J/(g·K)],[混合结束],f("mix_end_s"),[s]),
 ([内筒比热容],f("container_heat_j_gk"),[J/(g·K)],[金属参考比热],f("reference_heat_j_gk"),[J/(g·K)])))
原始时温记录（按先左列、后右列的顺序读取）：
#let half = int(calc.ceil(count("time_s") / 2))
#report-table(header: ([采样时刻/s], [水温/°C], [采样时刻/s], [水温/°C]),
 rows: range(1,half + 1).map(i => (reading("time_s",i),reading("temperature_c",i),
  if i + half <= count("time_s") { reading("time_s",i + half) } else { [] },
  if i + half <= count("time_s") { reading("temperature_c",i + half) } else { [] })))
#plot(((points: points("cooling_points"),label: [实测冷却曲线]),
 (points: points("before_line"),label: [混合前拟合],marks: false,color: red),
 (points: points("after_line"),label: [混合后拟合],marks: false,color: green),
 (points: points("correction_line"),label: [等面积修正线],marks: false,color: black)),
 x-label: [时间/s],y-label: [温度/°C],height: 6cm)
混合前拟合斜率 #result("before_slope") °C/s、截距 #result("before_intercept") °C；混合后斜率 #result("after_slope") °C/s、截距 #result("after_intercept") °C。

等面积时刻 $t_G=$#result("correction_time_s") s，修正温度 $T_2=$#result("corrected_before_c") °C、$T_3=$#result("corrected_after_c") °C。
#section[讨论与分析]
积分将采样点间温度视为线性变化，拟合假设所选冷却段近似直线；两条拟合线在混合区间应保持上、下顺序。采样过疏、温度探头滞后、蒸发和冷却非线性均可使修正失真。应对照原曲线检查混合区间与拟合残差，不能只依据等面积方程有解判断数据可靠。

未提供称量和温度传感器的误差预算，本报告不自动给出完整合成不确定度。温度传感器热容量未包含在内筒热容量中；请说明其影响，并设计测量传感器热容量或用冷却法测金属、液体比热容的方案。
#reflection()
#section[实验结论]
本次金属比热容为 #result("specific_heat_j_gk") J/(g·K)，即 #result("specific_heat_j_kgk") J/(kg·K)。相对于参考值 #result("reference_heat_j_gk") J/(g·K)，百分差为 #result("heat_error_percent")%。结论的适用性取决于所选混合区间、冷却线性及热容量假设。
#records()
