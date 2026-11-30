#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
用自发自收脉冲反射法测清水、50%/75%甘油及已做自选液体的声速、表观声衰减，学习逐差与选测拟合法，比较温度相关参考和不确定度。
#section[实验原理]
换能器至固定底面距离为l，一次反射往返距离2l；到达时刻包含固定电路延迟，两位置相减得$c=2(l_2-l_1)/(t_2-t_1)$。必须追踪同一底面一次回波，不能把反射块内部信号或发射脉冲混入。20个位置前后半段配成10对，可按实际偶数点数扩展；每对D=2(l后−l前)、Δt=t后−t前，最终$c=bar(D)/overline(Delta t)$。位置mm、时间μs换算输出m/s。

平面声压幅度模型$h=P_0 R exp(-2alpha l)$，同一反射界面和增益下，$alpha=ln(h_1/h_2)/(2(l_2-l_1))$。将各对$V_i=ln(h_i/h_(i+m))$，以$alpha=bar(V)/bar(D)$给Np/cm；dB/cm按本课8.686倍换算，源于声压幅比20log，而非强度比10log。几何扩散、近场、失准、频率依赖和界面变化可能造成表观衰减，未自动从指数模型中去除。

讲义不确定度规则：每对差值数量m，$u_B(D)=2 Delta_("仪")/sqrt(3m/2)$，$u(c)=c sqrt((u_A(Delta t)/overline(Delta t))^2+(u_B(D)/bar(D))^2)$。这里uA为均值重复性标准不确定度；声速式依讲义未另加D散布项。衰减式含V及D的均值散布和同一位置仪器项，按绝对偏导合成：
$u(alpha)=sqrt((u_A(V)/bar(D))^2+(bar(V)u_A(D)/bar(D)^2)^2+(bar(V)u_B(D)/bar(D)^2)^2)$。
使用D单位cm，在V均值为零时仍给有限绝对不确定度，不用相对误差式除零。未自动计示波器时基/幅度标定、配对相关性、温漂及几何模型，因此不是完整扩展不确定度。

选测拟合以往返位置2l(mm)为自变量，实际到达时刻(μs)带截距拟合，声速1000/斜率；ln(h)同样带截距拟合，Np/cm衰减为−10倍斜率。拟合不强制过原点，固定电路延迟和幅度比例只进入截距。
#section[实验仪器与操作]
脉冲信号发生器、水浸自发自收超声探头、液体槽、反射块、升降/水平调节台、数字示波器与温度计。调底部水平使回波最大，示波器信号占屏约50–80%；从近底处逐步上移20个位置，量程/增益保持一致，同一特征点读到达时刻及峰峰值。记录开始/结束温度，换清水、两种甘油溶液及自选液体重复。仪器位置误差限本次采用 #f("instrument_delta_mm") mm，课程默认0.01mm；浓度定义和溶液配制方式须在原始记录注明。
#section[数据记录与处理]
前后温度取算术均值，关联式采用讲义原图：水$c=1402.385+5.038813t-0.05799136t^2+0.0003287156t^3-0.000001398845t^4+0.000000002787860t^5$；50%甘油$c=1724.362+0.576289t-0.01436477t^2$；75%甘油$c=1881.335+1.228554t-0.005159514t^2$，t为℃、c为m/s。本实现输入温区限定0–100℃，未声称其为关联式完整标定范围；超出时需核对适用资料。
#for (key,label) in (("water","清水"),("glycerol50","50%甘油"),("glycerol75","75%甘油"),("custom","自选液体")) {
 subsection(text(label))
 if count(key+"_position_mm")==0 {[未做本选测，不补造测量。]} else {
  [开始 #f(key+"_start_c")℃，结束 #f(key+"_end_c")℃，均值 #result("lus_"+key+"_temperature_c")℃；本次参考声速 #result("lus_"+key+"_reference_m_s") m/s（自选液体为独立输入参考）。]
  report-table(header:([序号],[实际位置/mm],[一次反射时刻/μs],[峰峰值/mV]),rows:range(1,count(key+"_position_mm")+1).map(i=>(text(str(i)),reading(key+"_position_mm",i),reading(key+"_arrival_us",i),reading(key+"_amplitude_mv",i))))
  let m=int(count(key+"_position_mm")/2)
  report-table(header:([配对序号i],[D=2Δl/mm],[Δt/μs],[ln幅比],[c/m/s],[α/Np/cm]),rows:range(1,m+1).map(i=>(text(str(i)+" 与 "+str(i+m)),reading("lus_"+key+"_distance_mm",i),reading("lus_"+key+"_time_us",i),reading("lus_"+key+"_log_ratio",i),reading("lus_"+key+"_speed_m_s",i),reading("lus_"+key+"_alpha_np_cm",i))))
  [逐差D均值 #result("lus_"+key+"_mean_distance_mm") mm，Δt均值 #result("lus_"+key+"_mean_time_us") μs，ln幅比均值 #result("lus_"+key+"_mean_log_ratio")，仪器uB(D)=#result("lus_"+key+"_distance_b_mm") mm。]
  report-table(header:([c/m/s],[u(c)/m/s],[绝对百分差/%],[α/Np/cm],[u(α)/Np/cm]),rows:((result("lus_"+key+"_speed_m_s"),result("lus_"+key+"_speed_u_m_s"),result("lus_"+key+"_speed_error_pct"),result("lus_"+key+"_alpha_np_cm"),result("lus_"+key+"_alpha_u_np_cm")),))
  [分贝表示：α=#result("lus_"+key+"_alpha_db_cm") dB/cm，u=#result("lus_"+key+"_alpha_u_db_cm") dB/cm。诊断：#result("lus_"+key+"_state")。]
  let time-series=((points:points("lus_"+key+"_time_points"),label:[实测声时],line:false),)
  let amp-series=((points:points("lus_"+key+"_log_points"),label:[实测ln幅值],line:false),)
  if report.fields.at("fit_enabled")=="1" {
   time-series.push((points:points("lus_"+key+"_time_line"),label:[带截距拟合],marks:false,color:red))
   amp-series.push((points:points("lus_"+key+"_log_line"),label:[带截距拟合],marks:false,color:red))
  }
  plot(time-series,x-label:[往返位置2l/mm（零位可任意）],y-label:[到达时刻/μs])
  plot(amp-series,x-label:[往返位置2l/mm],y-label:[ln(峰峰幅值/mV)])
  if report.fields.at("fit_enabled")=="1" {[选测拟合声速 #result("lus_"+key+"_fit_speed_m_s") m/s，统计u=#result("lus_"+key+"_fit_speed_u_m_s") m/s；拟合衰减 #result("lus_"+key+"_fit_alpha_np_cm") Np/cm，统计u=#result("lus_"+key+"_fit_alpha_u_np_cm") Np/cm。]} else {[本次未执行选测拟合，图只保留实际点。]}
 }
}
#section[分析与讨论]
比较三种液体的声速与衰减，分析温漂、气泡、黏度、浓度、反射面和近场影响；检查增益与量程、同一回波的选择是否一致。比较逐差与已做拟合，说明各不确定度包含/遗漏的因素。负表观衰减需复查而不能解释为被动介质放大；提出装置改进及超声测量应用。
#reflection()
#section[实验结论]
给本次实际液体与温度、声速及不确定度、两单位表观衰减及适用假设；自选及拟合未做时如实注明。
#records()
