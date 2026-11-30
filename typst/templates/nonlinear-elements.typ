#import "base.typ": *
#import "charts.typ": *
#let result(key)=text(report.fields.at(key,default:""))
#let reading(key,i)=result(ix(key,i))
#show: report-layout
#cover()
#section[实验目的与仪器]
用电压/电流传感器研究白炽灯与红绿蓝LED的非线性伏安关系，估计静态/动态电阻、LED阈值与发光波长；选测稳压、雪崩、肖特基、开关二极管、不同光照的光电三极管及应用电路。采用采样率 #f("sample_rate_hz") Hz，灯量程 #f("lamp_current_limit_ma") mA，LED按本次实物上限 #f("led_current_limit_ma") mA。
#section[实验原理与方法]
灯丝温升导致非线性，课程经验式 $U=K I^n$。本报告以A为电流单位对正U/I拟合lnU=lnK+n lnI，报告K的单位为$upright("V")/upright("A")^n$。零及负读数仍保留，不能取对数的点不参加幂律；静态R=U/I，动态局部估计r=ΔU/ΔI，重复电流不除以0。割线取相邻实际采样点，不当严格微分或仪器内阻修正结果。

二极管理想关系I=Is(exp(qU/kT)−1)，在高电流时串联电阻等影响明显。课程阈值采用人工选择近直线导通段I=aU+b的零电流外推UD=−b/a；本报告不将指数曲线拟合截距混用为UD。粗估 $lambda approx (h c)/(e U_D)$，采用hc/e=1239.8419843320026 V·nm。该估计不等同光谱峰值测量，受温度、串联电阻及非辐射过程影响。

稳压管反向电流以负号输入，1mA和76mA附近动态电阻仅由包围实际电流的唯一相邻区间割线给出；无包围或多个交叉不外推。光电三极管不同光照独立编号，保持实际扫描顺序，不将曲线人为拼接。应用波形按实测时刻绘制，均值为样本均值，峰峰值为实测最大减最小；不同负载/时间窗不作虚假整流效率比较。
#section[实验操作]
电源/电压测量按课程5V设置。白炽灯滑动变阻器采用分压接法，LED内接电流表并串限流电阻。稳压和其他器件必须核对实物额定功率、电流与传感器量程，讲义中个别限流电阻取零不作为任意器件的安全额定依据。应用电路由实验室隔离低压设备与指导教师实施。曲线比较和光电门/整流滤波稳压电路实际搭建结果可在附图和反思中说明。
#section[原始数据与处理]
#report-table(header:([U/V],[I/mA],[静态R/Ω],[相邻动态r/Ω]),rows:range(1,count("lamp_v")+1).map(i=>(reading("lamp_v",i),reading("lamp_ma",i),reading("nl_lamp_static_ohm",i),reading("nl_lamp_dynamic_ohm",i))))
#plot(((points:points("nl_lamp_points"),label:[灯实际伏安]),),x-label:[电压/V],y-label:[电流/mA])
幂律n=#result("nl_lamp_exponent")，K=#result("nl_lamp_k") $upright("V")/upright("A")^n$，lnU对lnI的R²=#result("nl_lamp_log_r2")。拟合仅表示本次正读数覆盖区间，不跨零外推。
#report-table(header:([颜色1红2绿3蓝],[U/V],[I/mA],[人工选点0/1]),rows:range(1,count("led_color")+1).map(i=>(reading("led_color",i),reading("led_v",i),reading("led_ma",i),reading("led_fit",i))))
#for id in range(1,4){let k="nl_led_"+str(id)
 plot(((points:points(k+"_raw_points"),label:[颜色#id 实际伏安]),(points:points(k+"_line"),label:[人工选段直线],marks:false,color:red)),x-label:[电压/V],y-label:[电流/mA])
 par([颜色#id：a=#result(k+"_slope") mA/V，b=#result(k+"_intercept") mA，R²=#result(k+"_r2")，阈值 #result(k+"_threshold_v") V，粗估波长 #result(k+"_wavelength_nm") nm。])
}
#if count("device_kind")>0{
 par([其他器件本次额定上限 #f("device_current_limit_ma") mA。类型1稳压、2雪崩、3肖特基、4开关、5光电三极管。])
 report-table(header:([类型],[曲线编号],[U/V],[I/mA]),rows:range(1,count("device_kind")+1).map(i=>(reading("device_kind",i),reading("device_trace",i),reading("device_v",i),reading("device_ma",i))))
 for id in range(1,int(report.fields.at("nl_device_count"))+1){let k="nl_device_"+str(id)
  plot(((points:points(k+"_points"),label:[类型#result(k+"_kind") 曲线#result(k+"_id")]),),x-label:[实际带符号U/V],y-label:[实际带符号I/mA])
  if report.fields.at(k+"_kind")=="1"{par([反向1mA局部r：#result(k+"_r_1ma")；76mA局部r：#result(k+"_r_76ma") Ω。])}
 }
}
#if count("application_kind")>0{
 report-table(header:([类型1光电门2整流前3整流后4滤波后5稳压后],[实际t/s],[实际U/V]),rows:range(1,count("application_kind")+1).map(i=>(reading("application_kind",i),reading("application_time_s",i),reading("application_voltage_v",i))))
 for id in range(1,6){let k="nl_application_"+str(id)
 if points(k+"_points").len()>0{plot(((points:points(k+"_points"),label:[实际应用类型#id]),),x-label:[实际t/s],y-label:[U/V]);par([样本均值 #result(k+"_mean") V，实测峰峰值 #result(k+"_peak_to_peak") V。])}
 }
}
#section[分析与结论]
结合温升解释灯丝的静态/动态电阻差异，分析LED人工选段对阈值和波长粗估的影响。选测时比较单向导电、稳压区动态电阻及光照变化；保留实际电路、接线和原始波形，不将未做实验生成曲线。回归残差不包含传感器精度与模型系统偏差。
#reflection()
#records()
