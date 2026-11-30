#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
认识微波分光计、矩形波导与线偏振微波；检验反射、单缝衍射、马吕斯定律、迈克尔逊干涉和模拟简单立方晶体布拉格衍射，通过三类独立方法测波长并分析差异。
#section[实验原理]
微波与可见光同属电磁波，波长与装置尺寸相当时可直观观察衍射。固态源、可变衰减器、发射/接收喇叭、检波二极管和微安表组成测量链。本讲义按表头电流与强度成正比处理，量程与衰减须在同次扫描内保持不变，不能把未经标定的电流直接当电场振幅或绝对功率。

反射线、入射线和法线共面，反射角等于入射角；左右两次最大电流位置给角度幅值平均及与入射角之差。单缝远场强度 $I=I_0(sin u/u)^2$，$u=pi a sin phi/lambda$，第一零点给$lambda=a sin abs(phi_1)$。讲义将旁极大近似写成半整数条件，精确旁极大应解$tan u=u$；本报告仅用已识别第一极小，不把半整数近似用于精确测量，也不自动将中央凹陷当第一极小。

线偏振接收满足$I=I_0 cos^2 phi$。记录原始电流与实测暗电流，净电流对$cos^2 phi$作带截距拟合，斜率、截距和残差反映符合程度；拟合截距不自动等于已独立测得的暗电流。零附近净值可因噪声为负，保留原值。

迈克尔逊动镜单程移动L使光程差改变2L；连续同类极值相隔λ/2，不能把相邻极大与极小当半波长。每类2m个位置分两半，$lambda_i=2 abs(x_(i+m)-x_i)/m$。报告均值及均值重复性标准不确定度，未包括读数装置、微波漂移、极值定位及相关性。

模拟晶体使用金属球点阵，晶格常数a为邻近点阵间距；$d_(h k l)=a/sqrt(h^2+k^2+l^2)$。布拉格角θ相对晶面，$2d sin theta=k lambda$；本次实际输入β相对晶面法线，因此θ=90°−β，计算用$2d cos beta=k lambda$。代码1=(100)、2=(110)、3=(111)，不可将微波直接用来探测真实原子尺度晶格。
#section[实验仪器与操作]
微波分光计、金属反射板、单缝板、半透分束板、动/定反射板和简单立方模拟晶体。先把衰减调大防表头过载，逐步调整接近满度，保持量程；人和活动金属物体远离喇叭。反射按30–65°找左右最大；单缝两侧按约2°扫描，实际缝宽 #f("slit_width_mm") mm。接收器绕轴转动0–90°测偏振。迈克尔逊同向移动以减少回程，分别连续记录极小/极大。晶体中心与转轴重合，基准法线对零刻度，(100)基础扫描及选测其他晶面须分别调准。
#section[数据记录与处理]
本台实际参考波长 #f("reference_wavelength_mm") mm。下述波长百分差为（测量−参考）/参考×100%，保留符号，不将参考值当本次实测值。
#subsection[反射]
#report-table(header:([入射角/°],[左反射角/°],[右反射角/°],[平均/°],[平均减入射/°]),rows:range(1,count("reflection_incidence_deg")+1).map(i=>(reading("reflection_incidence_deg",i),reading("reflection_left_deg",i),reading("reflection_right_deg",i),reading("mw_reflection_mean_deg",i),reading("mw_reflection_difference_deg",i))))
#subsection[单缝衍射]
#report-table(header:([离中央角幅值/°],[左电流/μA],[右电流/μA]),rows:range(1,count("slit_angle_deg")+1).map(i=>(reading("slit_angle_deg",i),reading("slit_left_ua",i),reading("slit_right_ua",i))))
#plot(((points:points("mw_slit_left_points"),label:[左扫描]),(points:points("mw_slit_right_points"),label:[右扫描])),x-label:[相对中央角度幅值/°],y-label:[原始电流/μA])
人工结合曲线辨识的第一极小：左 #f("slit_left_min_deg")°、右 #f("slit_right_min_deg")°；波长分别 #result("mw_slit_left_wavelength_mm")、#result("mw_slit_right_wavelength_mm") mm，两侧平均 #result("mw_slit_mean_wavelength_mm") mm。百分差分别 #result("mw_slit_left_error_pct")%、#result("mw_slit_right_error_pct")%。有限角步长、近场、源方向性与环境反射会影响零点；未因离散表中某点最低就宣称精确零点。
#subsection[偏振与马吕斯定律]
独立暗电流或按简化采用值 #f("polar_dark_ua") μA；未独立测时须在讨论中说明。
#report-table(header:([偏振角/°],[原始电流/μA],[净电流/μA],[$cos^2 phi$]),rows:range(1,count("polar_angle_deg")+1).map(i=>(reading("polar_angle_deg",i),reading("polar_current_ua",i),reading("mw_polar_net_ua",i),reading("mw_polar_cos2",i))))
#plot(((points:points("mw_polar_angle_points"),label:[实测净电流]),(points:points("mw_polar_angle_line"),label:[带截距拟合],line:true)),x-label:[实际偏振角/°],y-label:[净电流/μA])
净电流=A cos²φ+B，A=#result("mw_polar_slope") μA、B=#result("mw_polar_intercept") μA，统计u(A)=#result("mw_polar_slope_u") μA、u(B)=#result("mw_polar_intercept_u") μA，R²=#result("mw_polar_r2")。未自动把统计不确定度扩展为完整误差预算。
#subsection[迈克尔逊同类极值与逐差]
#for (kind,label) in (("min","极小"),("max","极大")) {
 subsection(text(label+"读数"))
 report-table(header:([序号],[连续同类位置/mm]),rows:range(1,count("michelson_"+kind+"_mm")+1).map(i=>(text(str(i)),reading("michelson_"+kind+"_mm",i))))
 let m=int(count("michelson_"+kind+"_mm")/2)
 report-table(header:([配对i与i+m],[位移绝对值/mm],[λ/mm]),rows:range(1,m+1).map(i=>(text(str(i)+" 与 "+str(i+m)),reading("mw_michelson_"+kind+"_difference_mm",i),reading("mw_michelson_"+kind+"_wavelength_mm",i))))
 [本类m=#m，相隔m个同类周期；平均波长 #result("mw_michelson_"+kind+"_mean_mm") mm，均值重复性标准不确定度 #result("mw_michelson_"+kind+"_u_mm") mm，参考百分差 #result("mw_michelson_"+kind+"_error_pct")%。]
}
#subsection[模拟晶体布拉格衍射]
实际简单立方点阵间距a=#f("lattice_constant_mm") mm；角β相对晶面法线，不能换成喇叭臂之间的夹角。基础(100)须测，其他晶面只在有实际扫描时绘出。
#report-table(header:([晶面代码],[β/°],[原始电流/μA]),rows:range(1,count("bragg_plane")+1).map(i=>(reading("bragg_plane",i),reading("bragg_normal_deg",i),reading("bragg_current_ua",i))))
#for (code,label) in (("01","(100)"),("02","(110)"),("03","(111)")) {
 if report.plots.keys().contains("mw_bragg_"+code+"_points") {
  subsection(text(label+"扫描"))
  plot(((points:points("mw_bragg_"+code+"_points"),label:text(label)),),x-label:[相对法线入射角β/°],y-label:[原始电流/μA])
 }
}
#report-table(header:([峰晶面代码],[峰β/°],[级数k],[晶面间距/mm],[λ/mm],[百分差/%]),rows:range(1,count("bragg_peak_plane")+1).map(i=>(reading("bragg_peak_plane",i),reading("bragg_peak_normal_deg",i),reading("bragg_peak_order",i),reading("mw_bragg_spacing_mm",i),reading("mw_bragg_wavelength_mm",i),reading("mw_bragg_error_pct",i))))
峰由本次扫描人工识别，离散最大电流位置与真实峰中心可能不同；不据衍射强度自动推断结构因子或晶体缺陷。
#section[分析与讨论]
比较单缝、干涉和晶体方法的波长差异，讨论扫描步长、近场、喇叭有限尺寸、零位、杂散反射、检波器线性及过载影响。解释单缝中央凹陷为什么不应当第一极小；讨论偏振未消光与角度零点、环境反射的关系。拓展可比较4cm/8cm单缝或(110)/(111)晶面，将额外实际曲线和设置附后，不补造未测数据。
#reflection()
#section[实验结论]
按本次五部分数据判断反射与偏振规律，报告三法波长及测量条件；不把符合理论的合成数据或参考波长当实际测量结论。
#records()
