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
观察弦线驻波，研究共振频率与波腹数、弦长、张力和线密度的关系，并比较实测波速和理论波速。
#section[实验原理]
固定两端为波节时，$lambda_n=2 L/n$，$v=sqrt(F/mu)$，$f_n=n/(2 L) sqrt(F/mu)$。共振频率与 $n$、$1/L$、$sqrt(F)$、$1/sqrt(mu)$ 分别应成正比。改变后面三个量时取 $n=1$。按本课程讲义 $1 upright("kgf")=9.8 upright(N)$ 换算张力；$1 upright(g)/upright(m)=10^(-3) upright("kg")/upright(m)$，$1 upright("cm")=10^(-2) upright(m)$。
#section[实验仪器]
信号发生器、数字拉力计、导轨、独立劈尖、磁电驱动器、振动接收器、不同弦线及示波器。两劈尖间距离为有效弦长。
#section[实验内容]
预热并将拉力计清零，缓慢扫频观察稳定驻波，记录最大振幅附近的共振频率和波腹数。前三组采用同根弦线：依次改变波腹数、弦长、张力；第四组换用不同线密度弦线，保持弦长和张力不变。每次更换弦线须核对标签最大张力，禁止超过限值。振幅不宜过大；注意劈尖划伤及驱动器线圈发热。
#section[数据记录与处理]
前三组线密度 #f("common_density_g_m") g/m，标签最大张力 #f("common_max_kgf") kgf；变波腹数和变弦长组张力 #f("common_tension_kgf") kgf。变波腹数组弦长 #f("mode_length_cm") cm，变张力组弦长 #f("tension_length_cm") cm。变线密度组弦长 #f("density_length_cm") cm、张力 #f("density_tension_kgf") kgf。

#for (method,key,title,x-label) in (
 ("mode","mode_number","共振频率与波腹数",[波腹数 $n$]),
 ("length","length_cm","共振频率与弦长",[$1/L$/$upright("cm")^(-1)$]),
 ("tension","tension_kgf","共振频率与张力",[$sqrt(F)$/$upright("kgf")^(1/2)$]),
 ("density","density_g_m","共振频率与线密度",[$mu^(-1/2)$/$(upright(g)/upright(m))^(-1/2)$]),
) {
 subsection(text(title))
 report-table(size: 8*tpt, inset: 3*tpt,
  header: ([自变量原始值], [作图横坐标], [实测频率/Hz], [理论频率/Hz], [相对误差/%]),
  rows: range(1,count(key)+1).map(i => (reading(key,i),reading(method+"_x",i),reading(method+"_frequency_hz",i),reading(method+"_theory_hz",i),reading(method+"_error_percent",i))))
 if ("density","tension").contains(method) {
  report-table(header: ([序号], [波长/m], [实测波速/(m/s)], [理论波速/(m/s)]),
   rows: range(1,count(key)+1).map(i => ([#i],reading(method+"_wavelength_m",i),reading(method+"_speed_ms",i),reading(method+"_theory_speed_ms",i))))
 }
 if method == "density" {
  report-table(header: ([线密度/(g/m)], [该弦线最大张力/kgf]),
   rows: range(1,count(key)+1).map(i => (reading(key,i),reading("density_max_kgf",i))))
 }
 plot(((points: points(method+"_points"),label: [实测点],line: false),
  (points: points(method+"_line"),label: [带截距拟合],marks: false,color: red)),
  x-label: x-label,y-label: [共振频率/Hz])
 [拟合斜率 #result(method+"_slope")，截距 #result(method+"_intercept") Hz，$R^2=$#result(method+"_r2")。斜率单位为 Hz 除以图示横坐标单位。]
 parbreak()
}
#section[讨论与分析]
绘图采用带截距最小二乘直线作为模型诊断；理论预期过原点，应结合截距、各点相对误差及驻波稳定性判断线性关系，不能仅用拟合优度证明规律。按讲义保留相对误差的符号：$(f-f_0)/f_0 times 100%$，不取绝对值。实测与理论波速的相对误差等于同组频率相对误差，因为波长使用同一 $2L/n$。

本报告未计算完整合成不确定度；请据实记录频率、张力、弦长和线密度误差，讨论温度引起的张力变化、端点非理想固定、频率扫描过快及振幅过大的影响。驻波相邻波节之间各点同相，相邻两段反相，理想驻波不沿弦传递净能量。
#reflection()
#section[实验结论]
请结合四幅曲线、拟合截距和逐点相对误差，据实评价共振频率与波腹数、弦长倒数、张力平方根和线密度负二分之一次方的关系；说明实测波速和理论值差异的主要来源。未测或未稳定形成的模式须明确注明，不以理论结果代替观测。
#records()
