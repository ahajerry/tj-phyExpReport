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
观察光电效应的伏安特性，研究光强及频率的影响，通过截止电压与频率关系测定普朗克常数，并辨析阴极逸出功与实际电路偏置。
#section[实验原理]
爱因斯坦方程为 $h nu=A+e U_0$，其中 $U_0$ 取截止时仪器电压绝对值。令 $x=nu/(10^14 upright("Hz"))$，拟合 $U_0=k x+b$，有 $h=e k times 10^(-14)$。频率由 $nu=c/lambda$ 计算，c=299792458 m/s；按讲义 $e=1.602 times 10^(-19) upright(C)$，参考 $h_0=6.626 times 10^(-34)$ J·s。

固定波长、距离与电压时，入射光强近似随光阑面积即孔径平方变化；固定光阑与电压时，理想点光源照度近似反比于距离平方。网站同时画出原始关系及 I 对孔径平方、I 对距离倒平方的诊断拟合，不预设实际光源一定满足点源模型。
#section[实验仪器]
汞灯及电源、滤光片、光阑、光电管暗盒、微电流测试仪与导轨。伏安电流量程按 $times 10^(-10)$ A 记录；截止电压测量使用讲义规定的 $10^(-13)$ A 档以寻找零电流，截止组只录入电压，不把该电流档位乘入 $U_0$。
#section[实验内容]
预热至少 20 分钟，遮光调零，连接电压与微电流线。固定光阑和距离分别测五条汞谱线伏安曲线；在 404.7 nm 条件下改变光阑孔径及距离记录电流；逐条滤片寻找电流刚好为零的电压。变档后重新调零，避免背景光剧烈变化，严禁汞灯不经过滤片直接照射光电管，结束后盖好遮光盖。
#section[数据记录与处理]
#subsection[五种波长伏安特性]
孔径 #f("iv_aperture_mm") mm，距离 #f("iv_distance_mm") mm；表内全部电流为 $times 10^(-10)$ A。
#report-table(size:8*tpt,inset:3*tpt,header:([UAK/V],[365.0nm],[404.7nm],[435.8nm],[546.1nm],[577.0nm]),rows:range(1,count("iv_voltage_v")+1).map(i=>(reading("iv_voltage_v",i),reading("iv_current_365",i),reading("iv_current_404",i),reading("iv_current_435",i),reading("iv_current_546",i),reading("iv_current_577",i))))
#plot(((points:points("iv_365_points"),label:[365.0nm]),(points:points("iv_404_points"),label:[404.7nm],color:red),(points:points("iv_435_points"),label:[435.8nm],color:green),(points:points("iv_546_points"),label:[546.1nm],color:purple),(points:points("iv_577_points"),label:[577.0nm],color:orange)),x-label:[UAK/V],y-label:[$I/(10^(-10) upright(A))$])
#subsection[光阑与距离关系]
变光阑时 UAK=#f("aperture_voltage_v") V、距离 #f("aperture_distance_mm") mm；变距离时 UAK=#f("distance_voltage_v") V、孔径 #f("distance_aperture_mm") mm。两组使用 404.7 nm 光。
#for (key,title,x-label,fit-label) in (("aperture","光阑孔径",[孔径/mm],[孔径平方/mm²]),("distance","入射距离",[距离/mm],[距离倒平方/$upright("mm")^(-2)$])) {
 subsection(text(title))
 report-table(header:([原始长度/mm],[$I/(10^(-10) upright(A))$],[拟合自变量]),rows:range(1,count(key+"_mm")+1).map(i=>(reading(key+"_mm",i),reading(key+"_current",i),reading(key+"_x",i))))
 plot(((points:points(key+"_raw_points"),label:[实测点]),),x-label:x-label,y-label:[$I/(10^(-10) upright(A))$])
 plot(((points:points(key+"_points"),label:[实测点],line:false),(points:points(key+"_line"),label:[线性诊断],marks:false,color:red)),x-label:fit-label,y-label:[$I/(10^(-10) upright(A))$])
}
#subsection[截止电压与普朗克常数]
#report-table(size:8*tpt,inset:4*tpt,header:([波长/nm],[仪器UAK/V],[$nu/(10^14 upright("Hz"))$],[$U_0$绝对值/V]),rows:range(1,count("cutoff_wavelength_nm")+1).map(i=>(reading("cutoff_wavelength_nm",i),reading("cutoff_voltage_v",i),reading("frequency_14hz",i),reading("cutoff_magnitude_v",i))))
#plot(((points:points("cutoff_points"),label:[实测点],line:false),(points:points("cutoff_line"),label:[带截距拟合],marks:false,color:red)),x-label:[$nu/(10^14 upright("Hz"))$],y-label:[$U_0$/V])
斜率 #result("cutoff_slope") $upright(V)/(10^14 upright("Hz"))$，截距 #result("cutoff_intercept") V；h=(#result("planck_h") ± #result("planck_h_u")) J·s，带符号相对误差 #result("planck_relative_error_percent")%。
#section[讨论与分析]
普朗克常数标准不确定度仅传播带截距最小二乘斜率的残差统计，未计波长、截止电压、暗电流和接触电势系统误差。实际测得电流含正常光电流、阳极反向光电流及暗电流，零电流判别可能偏移。改变光强不应直接改变理想截止电压，但可能改变判别信噪比。

截距给出的表观逸出功为 #result("apparent_work_ev") eV，表观阈频 #result("apparent_threshold_hz") Hz；只有相关电路偏置得到控制且截距物理合理时，才能将其解释为阴极材料逸出功和截止频率。负表观值提示偏置或模型问题，不据此认定材料逸出功为负。
#reflection()
#section[实验结论]
根据实填波长和截止电压得到 h=#result("planck_h") J·s，相对讲义参考值的误差为 #result("planck_relative_error_percent")%。请据实比较五条伏安曲线、光阑面积关系与距离关系，并说明尚未纳入的误差来源。
#records()
