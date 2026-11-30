#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#let gaps=(6,5,4,3)
#let colors=(blue,red,green,purple)
#show: report-layout
#cover()
#section[实验目的]
利用PASCO转动传感器、铝盘与弹簧研究自由、阻尼和受迫振动；用静态挂码标定有效扭转常数、测几何转动惯量，比较四种磁铁距离下阻尼系数和共振曲线，选做实际相位差与理论的比较。
#section[实验原理]
薄圆盘绕中心法向轴$I=M R^2/2$，挂码扭矩$m g r$，有效扭转常数$K=m g r/Delta theta$；r为传感器滑轮实际半径，Δθ为挂码前后转角增量rad，不能用铝盘半径代替滑轮半径。无阻尼角频率$omega_0=sqrt(K/I)$，$T_0=2 pi sqrt(I/K)$。几何I忽略传感器转子、细绳和附件惯量，理论比较应讨论这些系统误差。

十个时刻按每半周期记录，五个逐差$Delta t_i=t_(i+5)-t_i$跨五个半周期，因此$T=(2/5) bar(Delta t)$，不能直接将差值或差值除5当完整周期。重叠时间差有关联，本报告不将五个差值当完全独立计时估计完整误差。

阻尼模型$I theta''+b theta'+K theta=0$，$beta=b/(2 I)$。本报告拟合
$ theta(t)=e^(-beta tau)(A cos(2 pi f_d tau)+B sin(2 pi f_d tau))+C, quad tau=t-t_("start") $。
对β、fd搜索，每组固定二者时同时线性求A/B/C，保留实际背景C；用全原始角位移，不先对正角度取对数或把负半周期丢掉。振幅为√(A²+B²)，相位atan2(−B,A)以该组起始时刻为零。β单位1/s，阻尼力矩系数b=2Iβ，二者不能混用。非线性求值用float64，给R²但没有置信区间或完整不确定度；拟合在搜索边界会拒绝，低R²仍需根据残差及实际模型评估。

理想恒定正弦驱动力矩下，幅值正比于$1/sqrt((omega_0^2-omega^2)^2+4 beta^2 omega^2)$，振幅共振角频率$omega_r=sqrt(omega_0^2-2 beta^2)$，仅在根号内为正时有非零频率峰。滞后相位由atan2(2βω,ω0²−ω²)给出；90°发生在ω=ω0，有限阻尼时与振幅峰ωr不同。课程将共振相位近似90°的描述需保留弱阻尼条件，不强令实测幅值峰等于90°。

讲义式(1.8)中的β/I与前文β=b/(2I)定义不一致；此处按运动方程(1.4)/(1.6)及解(1.7)的2β约定保持量纲一致，不再对β除以I。
#section[实验仪器与操作]
PASCO 850、机械驱动器、两个转动传感器、铝盘/两弹簧、细绳、支架、20g挂码和卡尺。安装细绳/弹簧后检查转角范围和两传感器同向符号，实际采样率 #f("sample_rate_hz") Hz（讲义50Hz）。测静态挂码前后角增量并量滑轮/盘直径；保持源关闭测自由与阻尼。磁铁实际距离在下表，不把名义距离当实测。

幅频按Capstone记录实际频率和稳定角振幅；讲义用负斜波驱动源频率0.001Hz、幅值3.1V、偏移6.1V、限制15V，至输出3.1V停止。驱动力矩可能随扫频和装置状态变化，未用未知电压—力矩关系强制拟合幅值理论模型。选测相位时在低频、峰附近、高频保存盘/驱动角速度时序，按同相位特征配对，不能混配峰谷或把相反传感器方向当相差180°。
#section[数据记录与处理]
#subsection[几何与静态标定]
#report-table(header:([物理量],[实测/采用值]),rows:(([盘质量/g],f("disk_mass_g")),([盘直径/mm],f("disk_diameter_mm")),([滑轮直径/mm],f("pulley_diameter_mm")),([挂码质量/g],f("calibration_mass_g")),([角增量/rad],f("calibration_angle_rad")),([g/(m/s²)],f("gravity_ms2"))))
I=#result("pasco_inertia") kg·m²，挂码扭矩 #result("pasco_torque") N·m，K=#result("pasco_k") N·m/rad；理论T0=#result("pasco_theory_period_s") s、f0=#result("pasco_theory_hz") Hz。
#subsection[自由振动半周期逐差]
#report-table(header:([半周期标记次序],[实际时刻/s]),rows:range(1,11).map(i=>(text(str(i)),reading("free_half_times_s",i))))
#report-table(header:([逐差组],[跨五个半周期的时间差/s]),rows:range(1,6).map(i=>(text(str(i)),reading("pasco_half_difference_s",i))))
完整周期T=#result("pasco_free_period_s") s，频率f=#result("pasco_free_hz") Hz，与几何理论相对误差 #result("pasco_free_error_pct")%。残余阻尼、角度与附件惯量可使自由测得值偏离无阻尼理论。
#subsection[四种阻尼波形与拟合]
频率搜索 #f("fit_frequency_min_hz")–#f("fit_frequency_max_hz") Hz，β上限 #f("fit_beta_max_s") /s。完整原始时间/角位移文本保留在下载源码data.json，PDF绘全部实际点和拟合曲线，不用拟合数据替代原始波形。搜索范围须涵盖实际振荡，不能仅靠收敛或高R²证明物理模型正确。
#for (index,gap) in gaps.enumerate() {
 let key="gap"+str(gap)
 subsection([实际磁铁距离 #f(key+"_actual_mm") mm])
 [实际采样 #text(str(count(key+"_time_s"))) 点，首时刻 #reading(key+"_time_s",1) s、末时刻 #reading(key+"_time_s",count(key+"_time_s")) s。]
 plot(((points:points("pasco_"+key+"_points"),label:[原始波形],line:false,color:colors.at(index)),(points:points("pasco_"+key+"_curve"),label:[指数正弦+背景拟合],marks:false,color:red)),x-label:[原始时间/s],y-label:[盘角位移/rad])
 [β=#result("pasco_"+key+"_beta_s") /s，b=#result("pasco_"+key+"_b") N·m·s/rad，fd=#result("pasco_"+key+"_damped_hz") Hz；起点振幅 #result("pasco_"+key+"_amplitude_rad") rad、起点相位 #result("pasco_"+key+"_phase_rad") rad、背景 #result("pasco_"+key+"_baseline_rad") rad，R²=#result("pasco_"+key+"_r2")。]
}
#subsection[四种幅频曲线]
#plot(gaps.enumerate().map(((index,gap))=>(points:points("pasco_gap"+str(gap)+"_response_points"),label:[名义#text(str(gap)) mm],color:colors.at(index))),x-label:[实际驱动频率/Hz],y-label:[稳定角振幅/rad])
#for gap in gaps {
 let key="gap"+str(gap)
 subsection([名义#text(str(gap)) mm原始幅频])
 report-table(header:([实际频率/Hz],[实际角振幅/rad]),rows:range(1,count(key+"_drive_hz")+1).map(i=>(reading(key+"_drive_hz",i),reading(key+"_amplitude_rad",i))))
 [已测点幅值峰频率 #result("pasco_"+key+"_peak_hz") Hz，角振幅 #result("pasco_"+key+"_peak_rad") rad。]
 if report.fields.at("pasco_"+key+"_resonance_hz",default:"")=="" {[几何ω0与本次β给根号内量不为正，模型无非零频率振幅共振峰，不填虚数频率。]} else {[几何ω0与实测β预测fr=#result("pasco_"+key+"_resonance_hz") Hz，实测离散峰与预测相对误差 #result("pasco_"+key+"_peak_error_pct")%。]}
}
实测最小β对应名义 #result("pasco_least_beta_gap") mm，未按磁铁距离直接预设阻尼顺序。比较其离散峰与理论无阻尼f0时仍需考虑残余阻尼和峰频步长，不自动宣称二者相等。
#subsection[相频选测]
#if count("phase_gap_code")==0 {[未输入实际配对时刻，不生成实测相频数据。]} else {
 report-table(size:8*tpt,header:([名义间距/mm],[实际频率/Hz],[驱动同相位时刻/s],[盘滞后时刻/s],[实测滞后/°],[本次β与几何ω0理论/°]),rows:range(1,count("phase_gap_code")+1).map(i=>(reading("phase_gap_code",i),reading("phase_frequency_hz",i),reading("phase_driver_time_s",i),reading("phase_disk_time_s",i),reading("pasco_phase_degrees",i),reading("pasco_phase_theory_degrees",i))))
 [滞后时间只允许0至一个周期，按360fΔt换算；保留超出理想0–180°范围的实际结果以供检查，不强制截断。]
 for gap in gaps {
  let key="pasco_gap"+str(gap)+"_phase"
  if report.plots.keys().contains(key+"_points") {
   [名义 #text(str(gap)) mm相频：]
   plot(((points:points(key+"_points"),label:[实测滞后],line:false),(points:points(key+"_line"),label:[相同频率处模型值],color:red)),x-label:[实际驱动频率/Hz],y-label:[滞后相位/°])
  }
 }
}
#section[讨论与分析]
比较阻尼对衰减包络、峰高/峰宽/峰频的影响，解释幅频曲线不对称及驱动幅值变化的干扰。检查角位移零点、传感器方向、盘/滑轮直径和挂码转角的单位，区分β与b、ω0与ωr。非线性搜索只是数值诊断，残差非随机或参数落界时应重新检查实际时间范围/采样/模型；不将拟合R²当完整不确定度。
#reflection()
#section[实验结论]
按实际几何、半周期逐差、四组阻尼波形及共振曲线填写，选测未做注明未测。实际Capstone设置、扫频过程、脉冲/触发条件和原始波形请随附件保存。
#records()
