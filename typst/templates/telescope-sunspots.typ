#import "base.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
自组开普勒望远镜并比较有限物距几何放大率与双眼对应读数；在教师指导下用专业太阳观测系统记录真实日面照片，人工分群/分型、读日面坐标、估计投影与球面面积及黑子相对数。
#section[实验原理]
长焦物镜成倒立实像，短焦目镜供眼观察。按本课程实际装置 $a < b < c < d$，U1=b−a、V1=c−b、U2=d−c，有限物距角放大率大小$M=V_1(U_1+V_1+U_2)/(U_1 U_2)$；不能直接当无限远物体的焦距比。课程读数法$M'=n L/e$，L按实际毫米尺长度mm数值、e为同时对应镜中刻线格数，n为测微目镜倍率；必须按同一刻度约定操作，不能将目镜格距与物尺mm随意互换。

太阳黑子群根据实际本影/半影形态人工分为A、B、C、D、E、F、G、H、J，单靠面积或黑点数不足以自动分类。群内多个本影分别计数，Wolf相对数$R=k(10g+f)$，g为群数、f为全部本影黑点个数；k为实际采用台站系数。群投影面积包含其最大单黑子，累计面积只累加全群，不将最大黑子重复相加。

本次实际UTC小时对相邻两日0h的L0作跨360°线性内插，取最短日变化；中经距西正，日面经度=(L0+中经距)模360°。P/B0按课程当日0h星历近似记录，用于真实图像方向/经纬网的对准；本报告不自动根据未经校正的照片猜太阳北点或黑子经纬度。

投影方格面积A、日面像半径R、黑子重心距r，$mu=sqrt(1-(r/R)^2)$。讲义数值Sd=A×百万/(πR²)，SP=Sd/μ，但文字称半球百万分量，与半球面积2πR²有因子2差异。本报告明确列Sd为投影圆盘百万分量、SP为“课程数值”，正确半球百万分量为SP/2；不能混用名称。日缘μ=0不给有限修正，接近日缘时误差显著放大；群面积用重心近似也不能替代逐像素球面重投影。
#section[实验仪器与操作]
光具座、光源、毫米尺、长焦凸透镜、去掉物镜头的测微目镜及白屏；调同轴，先双眼对应刻线，再找白屏中间实像位置。太阳部分只由教师演示专业太阳望远镜和批准的完整太阳滤光/投影系统；普通望远镜不得直接指向太阳观察。按现场流程拍真实日面图并保留原图，增强处理另存，勿用合成图替代。记录实际UTC时刻、天气、仪器与滤镜、星历来源及方向标记；分群/分型、面积重心和方格计数均对应同一照片。
#section[数据记录与处理]
#subsection[自组望远镜]
本次测微目镜n=#f("eyepiece_magnification")。
#report-table(header:([a/cm],[b/cm],[c/cm],[d/cm],[L/mm],[镜中格数e]),rows:range(1,count("ruler_a_cm")+1).map(i=>(reading("ruler_a_cm",i),reading("objective_b_cm",i),reading("image_c_cm",i),reading("eyepiece_d_cm",i),reading("ruler_span_mm",i),reading("image_divisions",i))))
#report-table(header:([U1/cm],[V1/cm],[U2/cm],[几何M],[测量M′],[绝对百分差/%]),rows:range(1,count("ruler_a_cm")+1).map(i=>(reading("scope_object_cm",i),reading("scope_image_cm",i),reading("scope_eye_cm",i),reading("scope_calculated",i),reading("scope_measured",i),reading("scope_difference_pct",i))))
两者均给放大率大小，像的正倒、视场和清晰度应按实际观察另记；未自动由理想模型代替现场观察或完整不确定度。
#subsection[实际日面观测与星历]
实际UTC日期 #result("scope_utc_date")，小时 #f("observation_ut_hour")；当日0h P=#f("solar_p_deg")°、B0=#f("solar_b0_deg")°、L0=#f("solar_l0_today_deg")°，次日0h L0=#f("solar_l0_next_deg")°；内插观测时L0=#result("scope_l0_interpolated_deg")°。照片太阳圆半径 #f("solar_radius_mm") mm；须附星历出处与原图方向，不将下面合成计算参考当实时天文位置。
#if count("spot_group_id")==0 {[本次记录零个黑子群；只有实际完成观测且原图确认无黑子时可据此报告无黑子日，天气未观测不能当作零。]} else {
 report-table(header:([群号],[人工分型],[本影黑点数],[纬度北正/°],[中经距西正/°],[日面经度/°]),rows:range(1,count("spot_group_id")+1).map(i=>(reading("spot_group_id",i),reading("scope_class",i),reading("spot_count",i),reading("spot_latitude_deg",i),reading("spot_cmd_deg",i),reading("scope_longitude_deg",i))))
 for (key,label) in (("group","全群"),("largest","本群最大单黑子")) {
  subsection(text(label+"面积"))
  report-table(header:([群号],[实测r/mm],[方格A/mm²],[r/R],[Sd圆盘百万分量]),rows:range(1,count("spot_group_id")+1).map(i=>(reading("spot_group_id",i),reading("spot_"+key+"_r_mm",i),reading("spot_"+key+"_area_mm2",i),reading("scope_"+key+"_ratio",i),reading("scope_"+key+"_sd_disk",i))))
  report-table(header:([群号],[源文SP数值（非半球单位）],[正确半球百万分量],[未确定说明]),rows:range(1,count("spot_group_id")+1).map(i=>(reading("spot_group_id",i),reading("scope_"+key+"_course_sp",i),reading("scope_"+key+"_hemisphere",i),reading("scope_"+key+"_state",i))))
 }
}
全群数g=#result("scope_group_count")、本影总数f=#result("scope_spot_count")，采用台站k=#f("station_k")，相对数R=#result("scope_relative_number")。仅对可确定投影修正的全群求和：课程SP数值 #result("scope_resolved_group_course_area")，正确半球百万分量 #result("scope_resolved_group_hemisphere_area")；若有日缘未确定群，此和不代表全部黑子总面积。
#section[分析与讨论]
解释有限物距与焦距比的区别、双眼对应和实像位置误差；太阳部分说明分群、形态、星历内插、图像方向及重心读网格方法。讨论日缘投影与面积单位因子2、图像处理和计数不确定性，不将日缘缺数填0或将未观测天气当无黑子日。
#reflection()
#section[实验结论]
报告本次自组望远镜倍率、真实日面观测与人工分类、坐标、面积及相对数，保留原照片和星历出处。
#records()
