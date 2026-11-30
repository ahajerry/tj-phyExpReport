#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#let fitplot(key,x,y)=plot(((points:points(key+"_points"),label:[实测/选段],line:false),(points:points(key+"_line"),label:[最小二乘拟合],marks:false,color:red)),x-label:x,y-label:y)
#let fittext(key)=[斜率 #result(key+"_slope")，截距 #result(key+"_intercept")，R²=#result(key+"_r2")。斜率回归标准不确定度 #result(key+"_slope_u")，仅包括残差分量。]
#show: report-layout
#cover()
#section[实验目的]
研究应变桥、电容位移及八种温度传感器的静态特性，比较单桥、半桥、全桥的灵敏度、非线性和迟滞；掌握温标、串联电阻及放大电压的换算，分析模型适用区间。
#section[实验原理]
应变片的电阻变化由材料应变效应产生，电桥将微小电阻变化转换为电压。单桥、半桥、全桥中应变片接入方向及受拉受压配置影响输出。按同一质量配对加减载电压，平均值作带截距最小二乘拟合。灵敏度为斜率V/g；非线性幅度为最大平均值残差除以实际满量程输出跨度A，迟滞为最大加减载差除以A，均乘100%。报告给幅度，不把±符号当负值。A须来自本次标定或仪器额定跨度，不自动用截距或观测最大电压代替。

差动变面积电容器将位移转换为输出电压；左移和右移分别使用实际位置拟合，不把次序当位移，也不在不同坐标位置强行相减。

RTD按 $R=R_0(1+alpha t)$，$alpha=k/R_0$。PTC在线性区用 $ln R=beta_p T+b$，NTC用 $ln R=beta_n/T+b$；T用K。热敏电阻必须显式选择线性段，原始全温区曲线仍保留。PN结在1mA恒流下拟合U–t；LM35拟合mV–t，截距是0℃输出偏差。AD590由串联电阻换算μA后拟合I–T(K)，截距是外推0K电流偏差，与0℃电流不可混淆。

热电偶与热电堆原始记录为放大后的mV，除实际增益再乘1000得μV。横坐标为热端减参考端温度。热电堆参考端NTC使用 $1/T_c=1/298.15+ln(R_c/R_(25))/beta$ 求参考端温度；不是将热端温度当环境温度。
#section[实验仪器与操作]
DH-SJ2-A应变/电容实验仪、ZKY-AEA0100温度传感器仪、温控台、万用表、砝码及位移调节器。桥路用±5V，不误接±15V；砝码总量不超过1kg，记录时单方向加载再卸载，不触碰敏感元件。先调差动放大器零位和增益并在原始附件记录，三种桥保持可比设置。

温控台按讲义先反接约11.5V制冷、再正接约8V制热，断电后换接；达到稳定后读数，电源限流时记录实际状态。讲义表格列−10至70℃、5℃间隔；实际可达范围随环境变化，未测点不补齐。LM35仅记录大于0℃的有效点，PN结保持1mA，AD590记录串联电阻压降。热电偶冷端与热电堆参考端分别测量，放大器增益保持一致并记录实际值。软件100℃上限仅为数据检查，不作为温控台加热设定值。
#section[数据记录与处理]
#subsection[应变桥加载与卸载]
#report-table(size:7.5*tpt,inset:2*tpt,header:([质量/g],[单加/V],[单减/V],[单均/V],[半加/V],[半减/V],[半均/V],[全加/V],[全减/V],[全均/V]),rows:range(1,count("bridge_mass_g")+1).map(i=>(reading("bridge_mass_g",i),..("single","half","full").map(k=>(reading(k+"_up_v",i),reading(k+"_down_v",i),reading("sensor_"+k+"_mean",i))).flatten())))
#plot((("single","单桥",blue),("half","半桥",red),("full","全桥",green)).map(((k,label,color))=>(points:points("sensor_"+k+"_points"),label:text(label),color:color)),x-label:[砝码质量/g],y-label:[加减载平均电压/V])
#report-table(header:([组桥],[灵敏度/(V/g)],[截距/V],[满量程A/V],[非线性幅度/%],[迟滞/%]),rows:(("single","单桥"),("half","半桥"),("full","全桥")).map(((k,label))=>(text(label),result("sensor_"+k+"_slope"),result("sensor_"+k+"_intercept"),f(k+"_fullscale_v"),result("sensor_"+k+"_nonlinearity_pct"),result("sensor_"+k+"_hysteresis_pct"))))
比较三种桥的实测斜率及残差，理论比例依赖接桥、放大增益与应变片状态，不预填1:2:4结论。
#subsection[电容位移的双向特性]
#for (key,label) in (("left","左移"),("right","右移")) {
 report-table(header:([位移/mm],[输出/V]),rows:range(1,count(key+"_x_mm")+1).map(i=>(reading(key+"_x_mm",i),reading(key+"_u_v",i))))
 fitplot("sensor_"+key,[实际位移/mm],[输出电压/V]);[ #text(label)：#fittext("sensor_"+key) ]
}
#subsection[温度传感器原始记录与特性]
#for (key,label,unit) in (("rtd","RTD","Ω"),("ptc","PTC","Ω"),("ntc","NTC","Ω"),("diode","PN结恒流1mA","V"),("lm35","LM35","mV"),("ad590","AD590串联电阻压降","V"),("couple","热电偶放大后电压","mV"),("pile","红外热电堆放大后电压","mV")) {
 subsection(text(label))
 report-table(size:8*tpt,header:([实际温度/℃],[原始输出/#text(unit)],[温度/K],[选段1/0]),rows:range(1,count(key+"_temperature_c")+1).map(i=>(reading(key+"_temperature_c",i),reading(key+"_output",i),reading("sensor_"+key+"_k",i),if ("ptc","ntc").contains(key){reading(key+"_fit",i)} else {[全组]})))
 if ("ptc","ntc").contains(key) {
  plot(((points:points("sensor_"+key+"_raw_points"),label:[全部实测]),),x-label:[实际温度/℃],y-label:[电阻/Ω])
  report-table(header:([温度/℃],[拟合横坐标],[ln(R/Ω)],[选段]),rows:range(1,count(key+"_output")+1).map(i=>(reading(key+"_temperature_c",i),reading("sensor_"+key+"_fit_x",i),reading("sensor_"+key+"_ln_r",i),reading(key+"_fit",i))))
  plot(((points:points("sensor_"+key+"_all_points"),label:[全部变换数据],line:false),(points:points("sensor_"+key+"_points"),label:[所选线性段],line:false,color:red),(points:points("sensor_"+key+"_line"),label:[所选段拟合],marks:false,color:green)),x-label:if key=="ntc" {[1/T / 1/K]} else {[绝对温度/K]},y-label:[ln(R/Ω)])
  [#fittext("sensor_"+key) 材料常数为斜率，PTC单位1/K，NTC单位K；仅适用于所选温区，不自动扩大为全区定律。]
 } else {
  let x=if key=="ad590" {[绝对温度/K]} else if ("couple","pile").contains(key) {[热端减参考端温差/℃]} else {[实际温度/℃]}
  let y=if key=="ad590" {[输出电流/μA]} else if ("couple","pile").contains(key) {[还原温差电动势/μV]} else {[输出/#text(unit)]}
  if key=="ad590" { [串联电阻 #f("ad590_resistance_ohm") Ω。]
   report-table(header:([温度/K],[电流/μA]),rows:range(1,count("ad590_output")+1).map(i=>(reading("sensor_ad590_k",i),reading("sensor_ad590_ua",i))))
  }
  if ("couple","pile").contains(key) {
   [实际增益 #f(key+"_gain") 倍；参考端温度 #if key=="pile" {result("sensor_pile_reference_c")} else {f("couple_reference_c")} ℃。]
   report-table(header:([温差/℃],[还原电动势/μV]),rows:range(1,count(key+"_output")+1).map(i=>(reading("sensor_"+key+"_delta_c",i),reading("sensor_"+key+"_uv",i))))
  }
  fitplot("sensor_"+key,x,y);fittext("sensor_"+key)
  if key=="rtd" {[α=#result("sensor_rtd_alpha") /℃，$R_0$与1000Ω相对误差 #result("sensor_rtd_r0_error_pct")%。]}
  if key=="diode" {[电压温度系数 #result("sensor_diode_mv_k") mV/K；与−2mV/K相对误差 #result("sensor_diode_error_pct")%。]}
  if key=="lm35" {[斜率与10mV/K相对误差 #result("sensor_lm35_error_pct")%；零点偏差为上列mV截距。]}
  if key=="ad590" {[斜率与1μA/K相对误差 #result("sensor_ad590_error_pct")%；上列μA截距为0K外推偏差。]}
 }
}
#section[讨论与分析]
解释应变桥增益、应变片温漂和接线对灵敏度的影响，结合加减载记录讨论迟滞；解释电容边缘效应、位移方向与非线性。比较RTD和热敏电阻的线性区、灵敏度与温度范围，说明PN结及集成温度传感器的差别。热电偶和热电堆参考端温度、实际增益的不确定度尚未合成，不能把回归残差分量当成完整测量不确定度。
#reflection()
#section[实验结论]
请据实测斜率、非线性、迟滞及选段残差填写结论；未测动态频率响应、共振或LabVIEW拓展不得写成已完成。实际接线图、放大器调零/增益记录、温控过程和拓展成果应随原始附件保存。
#records()
