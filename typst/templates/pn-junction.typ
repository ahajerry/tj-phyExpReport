#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)={let v=report.fields.at(key,default:"");let a=v.split(regex("[eE]"));if a.len()==2 {$#text(a.at(0)) times 10^(#text(str(int(a.at(1)))))$}else{text(v)}}
#let colors=(blue,red,green,purple,orange)
#let currents=(5,10,30,60,100,150,200,250,300)
#show: report-layout
#cover()
#section[实验目的]
研究硅管 PN 结的正向伏安及恒流温度特性，测玻尔兹曼常数并外推近似禁带宽度；比较 LED 在不同占空比下的电压与表面温度，标定 LED 电压—结温关系，研究结温与照度并求稳态热阻。
#section[实验原理]
在正向电压足够大、忽略反向饱和电流减项的条件下，$U_f=(n k_B T/q) ln(I_f/I_s)$。用 $U_f=A ln(I_f/upright(A))+B$ 拟合，室温组 $k_B=q A/(n T)$。q 取精确 SI 值 $1.602176634 times 10^(-19)$ C，n=#f("si_ideality") 为实填模型假设，不能把 n 的未知偏差解释成常数测量精度。原文式(1)与文字、式(3)存在记法差异，本报告依式(3)的强正向近似处理。

硅管恒流时，拟合 $U_f=S T_K+U_g$，斜率 S 是温度灵敏度，零 K 截距近似给禁带宽度数值（eV）；用摄氏度截距当禁带宽度会引入273.15S的误差。

LED 脉冲标定时在足够散热、热平衡条件下用表面温度代表结温；在工作状态不能直接令结温等于表面温度。各电流的电压—温度曲线分别作线性诊断。300mA 另给二次拟合 $U=a+b T+c T^2$。依据实填模型1线性/2二次反演工作电压，要求选定模型在标定区间单调下降，且待测电压处于该区间，不外推结温。

在固定光学几何条件下，照度作为相对发光输出指标，拟合 $ln E=A T_j+B$、$beta=-A$；不能把照度 lx 称为光通量 lm。稳态热阻为 $R_(theta)=(T_j-T_x)/(f_h U I)$，本实验 I=0.300A，转热比例 #f("heat_fraction")，为讲义0.85近似的可修订假设。
#section[实验仪器]
PN 结及玻尔兹曼常数实验仪、温控电源、LED 热学特性仪、照度探头、恒流激励及850接口。硅管电流按记录表 $times 10^(-7)$A 录入，LED 标定矩阵原表单位mV，照度组电压为V；接口电压的量程系数不能再乘入已经换算的读数。硅管温控上限100℃、电压2V、电流2nA–1mA；LED温控上限120℃。大电流正向测试使用合适恒流源，保护探头避免强光。
#section[实验内容]
先作四温度硅管伏安曲线；恒流降温组实际电流 #f("si_constant_ua") μA，记录温度和电压，不预填理论读数。LED 在1:1000、1:100、1:50及直流四模式下，每0.5min记录一次，持续5min；比较电压和表面温升。实际窄脉冲宽度 #f("pulse_width_us") μs，原文记录表写“周期10μs”、理论又用“脉宽10μs”，本报告不将二者当同一量；请附设备实际周期及采样位置。

在热平衡下记录九个电流档的LED标定矩阵；记录表6额外列15mA而表5没有该档，仅在选测有数据时输出。由300mA标定反演直流升温照度组及独立稳态热阻组；稳态必须由实际测量判断，程序不把最后一条时序自动认定为稳态。原文恒流降温步骤40–80℃与记录表30–80℃不完全一致，本报告使用实际记录温度。
#section[数据记录与处理]
#subsection[硅管四温度伏安特性]
四组实测温度为 #f("si_temperature_room_c")、#f("si_temperature_30_c")、#f("si_temperature_50_c")、#f("si_temperature_80_c") ℃。
#report-table(size:8*tpt,inset:3*tpt,header:([电流/$times 10^(-7)$A],[室温/V],[30℃组/V],[50℃组/V],[80℃组/V]),rows:range(1,count("si_current_e7")+1).map(i=>(reading("si_current_e7",i),reading("si_voltage_room_v",i),reading("si_voltage_30_v",i),reading("si_voltage_50_v",i),reading("si_voltage_80_v",i))))
#plot(("room","30","50","80").enumerate().map(((i,k))=>(points:points("pn_si_"+k+"_raw_points"),label:text(k+" 组"),color:colors.at(i))),x-label:[正向电压/V],y-label:[电流/$times 10^(-7)$A])
#plot(((points:points("pn_si_room_points"),label:[室温实测],line:false),(points:points("pn_si_room_line"),label:[带截距回归],marks:false,color:red)),x-label:[$ln(I/upright(A))$],y-label:[正向电压/V])
#report-table(header:([组],[U-lnI斜率/V],[截距/V],[R²]),rows:("room","30","50","80").map(k=>(text(k),result("pn_si_"+k+"_slope"),result("pn_si_"+k+"_intercept"),result("pn_si_"+k+"_r2"))))
室温测得 kB=(#result("pn_boltzmann") ± #result("pn_boltzmann_u")) J/K，相对讲义参考 $1.38065 times 10^(-23)$ J/K 百分差 #result("pn_boltzmann_error")%。
#subsection[硅管恒流温度特性]
#report-table(header:([温度/℃],[正向电压/V]),rows:range(1,count("si_temperature_c")+1).map(i=>(reading("si_temperature_c",i),reading("si_temperature_voltage_v",i))))
#plot(((points:points("pn_si_thermal_points"),label:[实测],line:false),(points:points("pn_si_thermal_line"),label:[线性拟合],marks:false,color:red)),x-label:[绝对温度/K],y-label:[正向电压/V])
灵敏度 #result("pn_sensitivity_mv_k") mV/K，零K近似禁带宽度 #result("pn_gap_ev") eV，相对讲义1.21eV百分差 #result("pn_gap_error")%。
#subsection[LED占空比与直流对比]
#for mode in ("1000","100","50","dc") {
 subsection(text(if mode=="dc" {"直流"}else{"1:"+mode}))
 report-table(size:8*tpt,inset:3*tpt,header:([时间/min],[正向电压/V],[表面温度/℃]),rows:range(1,12).map(i=>(reading("duty_time_min",i),reading("duty_"+mode+"_v",i),reading("duty_"+mode+"_c",i))))
 [5min内电压变化 #result("pn_duty_"+mode+"_delta_v") V，表面温度变化 #result("pn_duty_"+mode+"_delta_c") ℃。]
}
#plot(("1000","100","50","dc").enumerate().map(((i,k))=>(points:points("pn_duty_"+k+"_voltage_points"),label:text(k),color:colors.at(i))),x-label:[时间/min],y-label:[正向电压/V])
#plot(("1000","100","50","dc").enumerate().map(((i,k))=>(points:points("pn_duty_"+k+"_surface_points"),label:text(k),color:colors.at(i))),x-label:[时间/min],y-label:[表面温度/℃])
#subsection[LED电压—温度标定]
以下各电压均为原始mV，列标题为电流mA；绘图和回归已转为V。
#report-table(size:7*tpt,inset:2*tpt,header:([温度/℃],..currents.map(ma=>text(str(ma)))),rows:range(1,count("led_temperature_c")+1).map(i=>(reading("led_temperature_c",i),..currents.map(ma=>reading("led_"+str(ma)+"_mv",i)))))
#plot(range(1,count("led_temperature_c")+1).map(i=>(points:points("pn_led_iv_"+(if i < 10 {"0"}else{""})+str(i)+"_points"),label:[],color:colors.at(calc.rem(i - 1,5)))),x-label:[LED正向电压/V],y-label:[驱动电流/mA])
#plot(currents.enumerate().map(((i,ma))=>(points:points("pn_led_"+str(ma)+"_points"),label:text(str(ma)+"mA"),color:colors.at(calc.rem(i,5)))),x-label:[热平衡温度/℃],y-label:[正向电压/V])
#report-table(size:8*tpt,inset:3*tpt,header:([电流/mA],[K/(V/K)],[截距/V],[R²]),rows:currents.map(ma=>(text(str(ma)),result("pn_led_"+str(ma)+"_slope"),result("pn_led_"+str(ma)+"_intercept"),result("pn_led_"+str(ma)+"_r2"))))
#if count("led15_mv")>0 {
 subsection[15mA选测]
 report-table(header:([温度/℃],[原始电压/mV]),rows:range(1,count("led15_mv")+1).map(i=>(reading("led15_temperature_c",i),reading("led15_mv",i))))
 [灵敏度 #result("pn_led15_slope") V/K，R²=#result("pn_led15_r2")。]
}
#plot(((points:points("pn_sensitivity_points"),label:[线性回归灵敏度]),),x-label:[电流/mA],y-label:[K/(V/K)])
300mA二次诊断系数 a=#result("pn_led_quadratic_a") V，b=#result("pn_led_quadratic_b") V/K，c=#result("pn_led_quadratic_c") V/K²，R²=#result("pn_led_quadratic_r2")。
#plot(((points:points("pn_led_300_points"),label:[300mA实测],line:false),(points:points("pn_led_300_line"),label:[线性],marks:false,color:red),(points:points("pn_led_quadratic_curve"),label:[二次],marks:false,color:green)),x-label:[温度/℃],y-label:[300mA正向电压/V])
本次反演明确采用模型 #f("led_model")（1线性，2二次）。程序没有依据R²自动切换，也没有将二次模型外推至标定区间以外。
#subsection[300mA直流结温与照度]
#report-table(size:8*tpt,inset:3*tpt,header:([时间/s],[正向电压/V],[表面温度/℃],[反演结温/℃],[照度/lx]),rows:range(1,count("light_time_s")+1).map(i=>(reading("light_time_s",i),reading("light_voltage_v",i),reading("light_surface_c",i),reading("pn_light_junction_c",i),reading("light_lux",i))))
#plot(((points:points("pn_light_raw_points"),label:[实测照度与反演结温],line:false),(points:points("pn_light_exp_curve"),label:[指数诊断],marks:false,color:red)),x-label:[反演结温/℃],y-label:[照度/lx])
lnE–Tj斜率 #result("pn_light_log_slope") /K，截距 #result("pn_light_log_intercept")，β=#result("pn_light_beta") /K，R²=#result("pn_light_log_r2")。正β对应下降趋势；保留非预期趋势供检查，不预填“随结温降低/升高”的实测结论。
#subsection[独立稳态热阻记录]
#report-table(size:8*tpt,inset:3*tpt,header:([稳态电压/V],[反演结温/℃],[参考温度/℃],[热耗散/W],[热阻/(K/W)]),rows:range(1,count("thermal_voltage_v")+1).map(i=>(reading("thermal_voltage_v",i),reading("pn_thermal_junction_c",i),reading("thermal_reference_c",i),reading("pn_thermal_power_w",i),reading("pn_thermal_r_k_w",i))))
#section[讨论与分析]
小电流近似、品质因子、温度误差、自热、非线性和共同标定均会影响结果。kB仅传播室温U-lnI拟合斜率的回归统计误差；禁带宽度是长距离外推的近似，不能视作独立精密测量。LED反演、指数回归和热阻未自动合成标定、时延、热分数、表面接触及照度仪的完整不确定度。请据实说明稳态标准、脉宽/周期、占空比、采样时刻和光学几何；用实际现象评价最佳占空比及模型适用性。
#reflection()
#section[实验结论]
硅管 kB=#result("pn_boltzmann") J/K，温度灵敏度 #result("pn_sensitivity_mv_k") mV/K，近似禁带宽度 #result("pn_gap_ev") eV。LED各电流标定、300mA照度与热阻见实填记录；请结合残差与未计误差完成实际结论。
#records()
