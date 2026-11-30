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
理解固体热膨胀及线膨胀系数，了解 PID 温控方法，用恒温水浴和千分表测定金属线膨胀系数。
#section[实验原理]
在本实验温区内近似取线膨胀系数为常量，$Delta L=alpha L_0 Delta T$。首个平衡点作基准，$Delta T_i=T_i-T_0$，$Delta L_i=l_i-l_0$。带截距线性拟合 $Delta L=k Delta T+b$，由 $alpha=k/L_0$ 求线膨胀系数。保留截距用于检查基准偏移，不强制拟合通过原点。
#section[实验仪器]
金属线膨胀实验仪、紫铜棒、千分表、开放式 PID 温控实验仪及循环水路。棒长 #f("initial_length_mm") mm，参考线膨胀系数 #result("reference_alpha") $upright(K)^(-1)$。
#section[实验内容]
先加水至水位上限，检查水泵和循环水路，调整金属棒固定端与千分表接触。各温度点达到平衡后再读数，首点作为基准。逐级升温，设定温度不超过 60°C；记录实际温度，避免读数期间触动装置。操作中防止烫伤，实验后按要求排水。
#section[数据记录与处理]
#report-table(size: 8*tpt, inset: 4*tpt,
  header: ([序号], [设定/°C], [实测/°C], [千分表/mm], [$Delta T$/°C], [$Delta L$/mm]),
  rows: range(1,count("temperature_c")+1).map(i => ([#(i - 1)],reading("set_temperature_c",i),reading("temperature_c",i),reading("indicator_mm",i),reading("delta_temperature",i),reading("delta_length",i))))
#plot(((points: points("expansion_points"),label: [实测点],line: false),
 (points: points("expansion_line"),label: [线性拟合],marks: false,color: red)),x-label: [$Delta T$/°C],y-label: [$Delta L$/mm])
斜率 $k=$#result("expansion_slope") mm/°C，截距 $b=$#result("expansion_intercept") mm，$R^2=$#result("expansion_r2")。
#section[讨论与分析]
结果的不确定度仅为带截距最小二乘拟合的残差估计传播：$u(alpha)=u(k)/L_0$，未计棒长、温度与千分表系统误差。差分读数共用首个基准点，残差统计量不能替代完整含相关项的不确定度预算。

结合温度尚未平衡、棒与水浴温差、千分表接触和支架膨胀讨论误差方向。说明体膨胀系数与线膨胀系数的区别；各向同性小膨胀时体膨胀系数约为线膨胀系数的三倍。结合实际温控曲线讨论比例、积分、微分项的作用，并据实举例说明应用。
#reflection()
#section[实验结论]
$alpha=(#result("alpha") plus.minus #result("alpha_u")) upright(K)^(-1)$，相对于实填参考值的百分差为 #result("alpha_error_percent")%。不确定度只含拟合残差贡献。
#records()
