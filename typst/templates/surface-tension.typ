#import "base.typ": *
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
理解 Young-Laplace 方程与表面张力，比较吊环、最大气泡、悬滴、旋转滴等方法，学习称重传感器、微压力传感器和显微相机的数据处理。
#section[实验原理]
曲面两侧压差满足 $Delta P=sigma(1/R_1+1/R_2)$。吊环中心半径 $R=(D_o+D_i)/4$、环壁半径 $r=(D_o-D_i)/4$，$sigma=(F_拉-F_重)f/(4pi R)$。按讲义 Zuidema-Waters 经验修正，取正分支：
$ f=0.7250+sqrt(frac(0.09075(F_拉-F_重),pi^3 R^3 rho)+0.04534-1.679r/R) $。
上式全部采用 SI，修正因子根号项须非负。

最大气泡及液滴压力上升法在半球状态满足 $sigma=Delta P_(max)r/2$。悬滴与停滴利用软件拟合轴对称 Young-Laplace 轮廓，本网站保留仪器输出的表面张力和接触角，不将读数统计冒充轮廓拟合。旋转滴在长径比大于 4 时采用 Vonnegut 近似 $sigma=Delta rho omega^2 r^3/4$。

吊板在完全润湿且刚接触液面时，浮力可忽略、接触角为零，$sigma=F_净/L$。温度 10–60°C 的纯水参考式为 $sigma_0=75.796-0.145t-0.00024t^2$ mN/m。
#section[实验仪器]
液体表面张力综合实验仪、吊环及砝码、游标卡尺、称重和微压力传感器、注射器、显微相机及 CAST 软件。讲义卡尺误差 0.02 mm，仪表示数误差 0.5 单位，表面张力仪精度 0.5 mN/m。
#section[实验内容]
清洗容器、吊环和针头，避免油污与手触；吊环应轻拿轻放。标定称重传感器后测吊环尺寸与拉脱最大示数；记录最大气泡法读数和悬滴法 IFTAV；旋转滴保持镜头焦距不变，用已知标尺校准像素后测气泡半径和总长。按实际情况选做吊板、液滴压力上升或停滴测量，未做部分留空，不伪造观测。旋转结束及时关闭电机，检查阀门和酒精灯。
#section[数据记录与处理]
室温 #f("room_temperature_c")°C，水温 #f("water_temperature_c")°C，纯水参考值 #result("water_reference_sigma") mN/m，液体密度 #f("liquid_density_kg_m3") kg/m³，旋转滴界面密度差 #f("density_difference_kg_m3") kg/m³。
#subsection[吊环法]
砝码 #f("calibration_mass_g") g、对应示数 #f("calibration_reading")，吊环重力示数 #f("ring_weight_reading")，g=#f("gravity_ms2") m/s²。灵敏度 #result("ring_sensitivity") mN/单位。
#report-table(header:([外径/mm],[内径/mm]),rows:range(1,count("ring_outer_mm")+1).map(i=>(reading("ring_outer_mm",i),reading("ring_inner_mm",i))))
#report-table(header:([次数],[拉脱最大仪表示数]),rows:range(1,count("ring_pull_reading")+1).map(i=>([#i],reading("ring_pull_reading",i))))
平均外径 #result("ring_outer_mean") mm、内径 #result("ring_inner_mean") mm；R=#result("ring_radius_mm") mm、r=#result("ring_wall_mm") mm。平均拉脱示数 #result("ring_pull_mean")，净拉力 #result("ring_net_mn") mN，修正因子 f=#result("ring_correction")。
#report-table(header:([直接或导出量],[标准不确定度],[单位]),rows:(([外径],result("ring_outer_u"),[mm]),([内径],result("ring_inner_u"),[mm]),([平均拉脱示数],result("ring_pull_u"),[仪表单位]),([中心半径],result("ring_radius_u_mm"),[mm]),([净拉力],result("ring_net_u_mn"),[mN])))
吊环结果 σ=(#result("ring_sigma") ± #result("ring_sigma_u")) mN/m，百分差 #result("ring_error_percent")%。
#subsection[最大气泡与悬滴法]
#for (key,title) in (("bubble","最大气泡压力法"),("pendant","悬滴法 IFTAV")) {
 subsection(text(title))
 report-table(header:([次数],[仪器表面张力/(mN/m)]),rows:range(1,count(key+"_sigma_mn_m")+1).map(i=>([#i],reading(key+"_sigma_mn_m",i))))
 [均值 #result(key+"_mean") mN/m，A 类 #result(key+"_ua") mN/m，B 类 #result(key+"_ub") mN/m，合成标准不确定度 #result(key+"_u") mN/m；百分差 #result(key+"_error_percent")%。]
 parbreak()
}
#subsection[旋转滴法]
#report-table(size:8*tpt,inset:3*tpt,header:([半径/px],[总长/px],[标尺/px],[标尺/mm],[转速/(r/min)]),rows:range(1,count("rotor_radius_px")+1).map(i=>(reading("rotor_radius_px",i),reading("rotor_length_px",i),reading("scale_pixels",i),reading("scale_length_mm",i),reading("rotor_rpm",i))))
#report-table(header:([半径/mm],[长径比],[表面张力/(mN/m)]),rows:range(1,count("rotor_radius_px")+1).map(i=>(reading("rotor_radius_mm",i),reading("rotor_aspect",i),reading("rotor_sigma",i))))
均值 #result("rotor_mean") mN/m、百分差 #result("rotor_error_percent")%。请附旋转滴和标尺原图；不满足长径比条件时须使用完整轮廓分析，不能套用本近似。
#if count("plate_force_mn")>0 {
 subsection[吊板法（实际选做）]
 report-table(header:([净拉力/mN],[润湿周长/mm],[σ/(mN/m)]),rows:range(1,count("plate_force_mn")+1).map(i=>(reading("plate_force_mn",i),reading("plate_perimeter_mm",i),reading("plate_sigma",i))))
}
#if count("drop_pressure_pa")>0 {
 subsection[液滴压力上升法（实际选做）]
 report-table(header:([最大压差/Pa],[毛细管半径/mm],[σ/(mN/m)]),rows:range(1,count("drop_pressure_pa")+1).map(i=>(reading("drop_pressure_pa",i),reading("drop_radius_mm",i),reading("drop_sigma",i))))
}
#if count("sessile_sigma_mn_m")>0 {
 subsection[停滴法（实际选做）]
 report-table(header:([仪器σ/(mN/m)],[仪器接触角/°]),rows:range(1,count("sessile_sigma_mn_m")+1).map(i=>(reading("sessile_sigma_mn_m",i),reading("sessile_angle_deg",i))))
 [平均表面张力 #result("sessile_mean") mN/m、平均接触角 #result("sessile_angle_mean")°。]
}
#section[讨论与分析]
重复测量的 A 类不确定度为均值标准不确定度。卡尺 B 类为 0.02/√3 mm；重复拉脱示数 B 类为 0.5/√3 单位。标定砝码示数和吊环重力示数为单次测量，各取标准不确定度 0.5 单位，不再除以 √3。砝码质量和 g 视为常数，按讲义忽略修正因子 f 的不确定度。

净拉力直接用 $F=m g(z_拉-z_重)/z_标$ 传播，保留共用标定灵敏度的相关性，避免把它重复当成独立误差；$u(sigma)/sigma=sqrt((u(F)/F)^2+(u(R)/R)^2)$。气泡和悬滴读数的 B 类为 0.5/√3 mN/m。旋转滴及可选吊板、液滴压力结果未自动合成像素、压差、尺寸和密度的仪器不确定度，不能与前三种方法的合成不确定度混称。

请比较各方法的污染、温度、润湿、进液速率和图像校准误差；解释表面活性剂对吹泡泡的影响。若选做双液滴压差演示，请结合 Young-Laplace 方程据实补充测得压差和轮廓，不用本报告证明已完成操作。
#reflection()
#section[实验结论]
四种方法的表面张力分别为吊环 #result("ring_sigma")、最大气泡 #result("bubble_mean")、悬滴 #result("pendant_mean")、旋转滴 #result("rotor_mean") mN/m。参考值 #result("water_reference_sigma") mN/m。应结合各自误差预算和原图说明方法间一致性，不直接用拟合仪器的输出宣称独立验证其算法。
#records()
