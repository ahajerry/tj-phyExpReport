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
利用旋转液面的抛物面形状测量重力加速度，研究液面凹面镜焦距与转速关系，并通过张丝悬柱的转矩平衡测量液体粘滞系数。
#section[实验原理]
匀速旋转液面满足 $y=omega^2 x^2/(2g)+y_0$，$omega=2pi n/60$。体积守恒使半径 $R/sqrt(2)$ 处的液面高度不变。桶内径为 D、最高与最低液面高度差为 $Delta h$ 时，$g=pi^2 D^2 n^2/(7200 Delta h)$。

斜率法在 $R/sqrt(2)$ 处平行转轴入射。$tan(2theta)=d/(H-h)$，$tan(theta)=q/(1+sqrt(1+q^2))$，其中 $q=d/(H-h)$。带截距拟合 $tan(theta)=k n^2+b$，有 $g=2pi^2 D/(3600sqrt(2)k)$。抛物面焦距 $f=g/(2omega^2)$，实测焦距 $f=x+Delta h$。

悬柱半径 $R_2$、桶半径 $R_1$、浸入深度 L、底面间距 $Delta z$；张丝半径 r、长度 $L'$、切变模量 G。侧面及底面阻力矩分别为 $4pi eta L omega R_1^2 R_2^2/(R_1^2-R_2^2)$、$pi eta R_2^4 omega/(2Delta z)$，张丝转矩为 $pi G r^4 theta/(2L')$。两者平衡得到
$ eta=frac(G r^4 theta,2 L' omega (4 L R_1^2 R_2^2/(R_1^2-R_2^2)+R_2^4/(2Delta z))) $。
#section[实验仪器]
DH4609 旋转液体综合实验仪、游标卡尺、温度计和张丝悬柱。转速仪分辨率 0.01 r/min，幕面标尺 1 mm/格。张丝半径必须由实际测量或标定确定，不能将约 0.1 mm 的名义直径当作半径。
#section[实验内容]
调平装置并用自准直法调整激光平行转轴。依次进行高度差法、固定入射位置的斜率法、垂直屏幕聚焦测量和低转速悬柱扭转测量。每个稳定扭转角记录三次转速，测量浸入深度和底面间距；避免激光入眼，等待液体及悬柱稳定，不用湍流数据套用层流公式。
#section[数据记录与处理]
测 g 时桶内径 #f("bucket_diameter_cm") cm；屏幕高 #f("screen_height_mm") mm，静止液面高 #f("liquid_height_mm") mm。参考 g=#f("reference_g") m/s²。
#subsection[高度差法]
#report-table(header: ([转速/(r/min)],[高度差/cm],[g/(m/s²)]),rows:range(1,count("height_rpm")+1).map(i=>(reading("height_rpm",i),reading("height_difference_cm",i),reading("height_g",i))))
平均 g=#result("height_g_mean") m/s²，均值标准不确定度（仅重复性）#result("height_g_u") m/s²，百分差 #result("height_error_percent")%。
#subsection[斜率法]
#report-table(size:8*tpt,inset:3*tpt,header:([转速],[BC/mm],[$n^2$],[$tan(2theta)$],[$theta$/°],[$tan(theta)$]),rows:range(1,count("slope_rpm")+1).map(i=>(reading("slope_rpm",i),reading("spot_distance_mm",i),reading("slope_n_squared",i),reading("slope_tan2theta",i),reading("slope_theta_deg",i),reading("slope_tan_theta",i))))
#plot(((points:points("rotation_points"),label:[实测点],line:false),(points:points("rotation_line"),label:[带截距拟合],marks:false,color:red)),x-label:[$n^2$ / $(upright(r)/upright(min))^2$],y-label:[$tan(theta)$])
斜率 #result("rotation_slope")，截距 #result("rotation_intercept")；g=(#result("slope_g") ± #result("slope_g_u")) m/s²，百分差 #result("slope_error_percent")%。
#subsection[焦距与转速]
#report-table(size:8*tpt,inset:3*tpt,header:([转速],[x/mm],[Δh/mm],[实测f/mm],[理论f/mm],[百分差/%]),rows:range(1,count("focus_rpm")+1).map(i=>(reading("focus_rpm",i),reading("focus_position_mm",i),reading("focus_offset_mm",i),reading("focus_measured_mm",i),reading("focus_theory_mm",i),reading("focus_error_percent",i))))
#plot(((points:points("focus_points"),label:[实测焦距]),(points:points("focus_theory_points"),label:[参考g理论值],color:red)),x-label:[转速/(r/min)],y-label:[焦距/mm])
#subsection[粘滞系数]
张丝 G=#f("wire_modulus_gpa") GPa、半径 #f("wire_radius_mm") mm、长度 #f("wire_length_cm") cm；液体温度 #f("temperature_c")°C、该温度实填参考粘度 #result("reference_viscosity_pas") Pa·s。
#report-table(size:8*tpt,inset:3*tpt,header:([扭转角/°],[转速1],[转速2],[转速3],[平均转速],[η/(Pa·s)]),rows:range(1,count("twist_deg")+1).map(i=>(reading("twist_deg",i),reading("viscosity_rpm_1",i),reading("viscosity_rpm_2",i),reading("viscosity_rpm_3",i),reading("viscosity_rpm_mean",i),reading("viscosity_pas",i))))
#report-table(size:8*tpt,inset:3*tpt,header:([组],[$R_1$/mm],[$R_2$/mm],[L/mm],[Δz/mm],[底面阻力比例]),rows:range(1,count("twist_deg")+1).map(i=>([#i],reading("bucket_radius_mm",i),reading("cylinder_radius_mm",i),reading("immersed_length_mm",i),reading("bottom_gap_mm",i),reading("bottom_drag_fraction",i))))
#section[讨论与分析]
高度差法与粘度的均值不确定度只含组间离散性；斜率法仅传播回归斜率标准不确定度。没有自动计入直径、标尺、张丝模量及半径误差，不能作为完整合成不确定度。张丝半径以四次方影响粘度，底面间距较小时不能忽略底面阻力。焦距理论值独立使用参考 g，未用实测焦距反求 g 来构造一致性。

请分析液面稳定、水平调整、斜率法入射半径、焦点判别、温度变化和层流假设对结果的影响，并比较两种测 g 方法。
#reflection()
#section[实验结论]
高度差法 g=#result("height_g_mean") m/s²，斜率法 g=#result("slope_g") m/s²；平均粘度 η=#result("viscosity_mean") Pa·s，其均值标准不确定度（仅组间离散性）为 #result("viscosity_u") Pa·s，百分差 #result("viscosity_error_percent")%。焦距关系应结合曲线和逐点偏差据实评价。
#records()
