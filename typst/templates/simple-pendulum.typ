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
研究单摆周期与摆角、摆长的关系；用零摆角外推法及变摆长法分别测定重力加速度，比较模型近似与测量误差。

#section[实验原理]
摆长取悬点至球心的距离 $L=L_1+r$。小角度时 $T_0=2 pi sqrt(L/g)$；保留有限摆角的首个修正项，$2T approx 2T_0 (1+1/4 sin^2(theta/2))$。令 $x=sin^2(theta/2)$，带截距拟合 $2T=a x+b$，有 $T_0=b/2$、$g=16 pi^2 L/b^2$。改变摆长时保持摆角小于 $3 degree$，拟合 $T^2=k L+c$，有 $g=4 pi^2/k$。

#section[实验仪器]
FD-CTP-C 型计算机实测物理实验仪、单摆装置、光电门和实验主机。讲义装置摆球直径为 20 mm，实际计算使用实填半径。记录双周、单周计数设置，避免计时因子重复换算。

#section[实验内容]
调节摆绳并测量悬点至球心距离，释放摆球使其在铅垂面内摆动。固定摆长时改变摆角，各记录五次双周期；改变摆长时保持小摆角，各记录五次单周期。检查遮光套管位于光电门中央，测量过程中避免支架移动和横向摆动。

#section[数据记录与处理]
固定摆线长 #f("string_length_m") m，球半径 #f("ball_radius_m") m，总摆长 #f("fixed_length_m") m；变摆长实验摆角 #f("small_angle_deg")°。

#for (method, key, title) in (("angle", "angle_deg", "固定摆长：双周期 2T / s"), ("length", "length_m", "改变摆长：单周期 T / s")) {
  subsection(text(title))
  report-table(size: 8*tpt, inset: 3*tpt,
    header: ((if method == "angle" { [摆角/°] } else { [摆长/m] }), [第1次], [第2次], [第3次], [第4次], [第5次], [平均/s]),
    rows: range(1, count(key)+1).map(i => (reading(key,i),) + range(1,6).map(j => reading(method+"_time_"+str(j),i)) + (reading(method+"_time_mean",i),)))
}

#report-table(header: ([$sin^2(theta/2)$], [$overline(2T)$/s], [$u_A(2T)$/s]),
  rows: range(1,count("angle_deg")+1).map(i => (reading("angle_x",i),reading("angle_time_mean",i),reading("angle_time_sem",i))))
#plot(((points: points("angle_points"), label: [实测点], line: false),
  (points: points("angle_line"), label: [线性拟合], marks: false, color: red)),
  x-label: [$sin^2(theta/2)$], y-label: [$2T$/s])
拟合斜率 #result("angle_slope") s、截距 #result("angle_intercept") s、$R^2=$#result("angle_r2")，外推单周期 #result("zero_angle_period_s") s。

#report-table(header: ([$L$/m], [$overline(T)$/s], [$u_A(T)$/s], [$overline(T)^2$/$upright(s)^2$]),
  rows: range(1,count("length_m")+1).map(i => (reading("length_m",i),reading("length_time_mean",i),reading("length_time_sem",i),reading("length_y",i))))
#plot(((points: points("length_points"), label: [实测点], line: false),
  (points: points("length_line"), label: [线性拟合], marks: false, color: red)),
  x-label: [$L$/m], y-label: [$T^2$/$upright(s)^2$])
拟合斜率 #result("length_slope") $upright(s)^2/upright(m)$、截距 #result("length_intercept") $upright(s)^2$、$R^2=$#result("length_r2")。

#section[讨论与分析]
五次计时的均值标准不确定度为 $u_A=sqrt(sum (t_i-overline(t))^2/(5 dot 4))$。拟合使用各点均值、带截距且不加权；表中重力加速度的不确定度仅传播拟合残差对截距或斜率的贡献，分别为 $u(g)/g=2u(b)/abs(b)$ 和 $u(g)/g=u(k)/abs(k)$。尚未包含摆长、摆角、时基和模型截断误差，不能作为完整合成或扩展不确定度。

请结合摆球半径与线长之比、摆角衰减、支架稳定性、光电门触发和各拟合残差评价两种方法；零角外推是有限摆角近似，不保证大摆角下的准确性。
#reflection()

#section[实验结论]
零角外推法得到 $g=(#result("angle_g") plus.minus #result("angle_g_u")) upright(m)/upright(s)^2$；变摆长法得到 $g=(#result("length_g") plus.minus #result("length_g_u")) upright(m)/upright(s)^2$。相对于参考值 #result("reference_g") $upright(m)/upright(s)^2$，百分差分别为 #result("angle_error_percent")% 和 #result("length_error_percent")%。不确定度范围见上节。
#records()
