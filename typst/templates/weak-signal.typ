#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)={let v=report.fields.at(key,default:"");let a=v.split(regex("[eE]"));if a.len()==2 {$#text(a.at(0)) times 10^(#text(str(int(a.at(1)))))$} else {text(v)}}
#let frequency-points(key)=points(key).map(p=>(p.at(0)/1000,p.at(1)))
#show: report-layout
#cover()
#section[实验目的]
学习数字锁相放大器的同相、正交及幅值/相位读数，在强噪声背景提取微弱信号，测方波谐波、四线微小阻抗、变容二极管结电容及电阻热噪声，分析时间常数、滤波陡降、参考相位和等效噪声带宽。
#section[实验原理]
锁相检测将输入与同频参考相乘后低通，X、Y为正交分量，$R=sqrt(X^2+Y^2)$。同频干扰仍可能被检测，锁相不是任意噪声的完全消除器。正弦有效值为峰值除以$sqrt(2)$，峰峰值除以$2 sqrt(2)$；报告各电压均使用有效值，方波输入明确采用峰峰值。

信噪比 $upright("SNR")=20 log_10(V_s/V_n)$。50%占空比、去直流的理想方波，奇数阶正弦有效值 $V_n=2 E/(sqrt(2) pi n)$，E为衰减后方波峰峰值。讲义展开式将n重复写在总系数和级数中，按其分项式及基波225.113μV计算，不重复除n。TTL 5Vpp经80dB电压衰减是500μVpp，不能把5V或500μV直接当正弦有效值；原表实测列mVrms应换成μVrms后输入。

四线法用标准电阻求激励电流，电压检测端高阻减小引线压降影响。手动按 $Z_x=R_s (X_d+i Y_d)/(X_s+i Y_s)$，实部$R_s(X_d X_s+Y_d Y_s)/(X_s^2+Y_s^2)$，虚部$R_s(Y_d X_s-X_d Y_s)/(X_s^2+Y_s^2)$。两次测量须保持参考相位和增益一致。容性阻抗在本报告$e^(i omega t)$约定下虚部为负，$C=-1/(2 pi f upright("Im") Z)$；讲义把容性大小写为正$1/(omega C)$，报告保留复数符号，不取绝对值遮蔽相位错误。自动法单独保留程序导出实部/虚部，不编造原始电压；纯电阻按实部与参考电阻比较，电容按虚部换算C并同时显示实部损耗。

变容实验电容分压给 $C_x=C_0 V_("out")/(V_("in")-V_("out"))$，C0通常6.8nF，激励通常10mVrms、10kHz。输出R须小于激励，反偏电压按实际幅值记录，不把图示曲线当测量值。

热噪声开路谱密度 $e_n=sqrt(4 k T R)$，讲义k=$1.38 times 10^(-23)$ J/K。T输入实测K（摄氏度加273.15，讲义273.16是旧近似）。按讲义对原始X序列去均值，使用总体均方差 $D=sum (X_i-bar(X))^2/N$，总噪声为$sqrt(D)$，谱密度为$sqrt(D/upright("ENBW"))$。这不是均值标准误差，不能再除以$sqrt(N)$。

6、12、18、24dB/oct分别对应ENBW=1/(4τ)、1/(8τ)、3/(32τ)、5/(64τ)，等待5τ、7τ、9τ、10τ后采样。实测50Ω端接组按讲义近似仪器本底，对其他组三个方差减去本底方差再开方。50Ω本身有热噪声且输入负载影响传递，扣除结果仅为本配置近似；负差保留并标注未分辨，不截为0或报告虚假的零噪声。
#section[实验仪器与操作]
OE1022/OE1022E锁相放大器、微弱信号教学实验仪、示波器、BNC线、四线夹具、标准电阻、电容与变容二极管、采样软件。原始附件记录输入方式、耦合、灵敏度、动态储备、过载状态、参考相位及波形；完成基础操作时保存X/Y/R/θ及不同时间常数、陡降、储备的比较，软件不生成未测波形。

强噪声组实际频率 #f("signal_frequency_hz") Hz、τ=#f("signal_tc_s") s、陡降 #f("signal_slope_db") dB/oct。方波按实际TTL及衰减测不同奇数阶。四线夹具HF/HS和LF/LS分别配对，手动继电器DA=0/5V切换被测件/标准电阻；换接和自动程序读数必须来自同次测量。变容测量频率 #f("varactor_frequency_hz") Hz，激励 #f("varactor_input_mv") mVrms，C0=#f("varactor_c0_nf") nF。

热噪声通常参考997Hz、τ=1s、24dB/oct、50ms间隔，待稳定约10分钟后保存数据，随后换1kΩ/10kΩ/100kΩ。讲义要求每组超过1000点；本报告每组至少1001个实际X读数，不复制补点。输入实际温度 #f("noise_temperature_k") K、τ=#f("noise_tc_s") s、陡降 #f("noise_slope_db") dB/oct、间隔 #f("noise_sample_interval_s") s；ENBW=#result("weak_noise_enbw_hz") Hz、建议稳定等待 #result("weak_noise_wait_s") s。采样起点应已稳定，有限间隔/滤波相关性影响统计，不能仅按样本数认定独立。
#section[数据记录与处理]
#subsection[强噪声中的正弦信号]
#report-table(size:8*tpt,header:([待测/mVrms],[噪声/mVrms],[SNR/dB],[锁相R/mVrms],[θ/°],[示波器/mVrms],[锁相有符号误差/%]),rows:range(1,count("signal_input_mv")+1).map(i=>(reading("signal_input_mv",i),reading("signal_noise_mv",i),reading("weak_snr_db",i),reading("signal_lockin_mv",i),reading("signal_phase_deg",i),reading("signal_scope_mv",i),reading("weak_signal_error_pct",i))))
请随附件保存对应示波器波形，不将示波器总有效值误称纯信号R，也不默认不同时常数下读数已稳定。
#subsection[方波奇次谐波]
TTL峰峰值 #f("ttl_vpp_v") V，电压衰减 #f("attenuation_db") dB，衰减后E=#result("weak_square_vpp_uv") μVpp。
#report-table(header:([阶数],[理论/μVrms],[实测/μVrms],[有符号误差/%]),rows:range(1,count("harmonic_order")+1).map(i=>(reading("harmonic_order",i),reading("weak_harmonic_theory_uv",i),reading("harmonic_r_uv",i),reading("weak_harmonic_error_pct",i))))
#plot(((points:points("weak_harmonic_theory_points"),label:[理想50%方波]),(points:points("weak_harmonic_measured_points"),label:[实测],color:red,line:false)),x-label:[奇数谐波阶数],y-label:[谐波有效值/μV])
#subsection[四线阻抗：手动与自动独立记录]
标准电阻Rs=#f("standard_r_ohm") Ω；待测电阻参考 #f("reference_r_ohm") Ω，电容参考 #f("reference_c_nf") nF。不同频率须记录实际参考状态，理想参考不能替代元件校准值。
#for (key,label,is-c) in (("manual_r","手动电阻",false),("manual_c","手动电容",true),("auto_r","自动电阻",false),("auto_c","自动电容",true)) {
 subsection(text(label))
 if key.starts-with("manual") {
  report-table(size:8*tpt,header:([频率/Hz],[Xd/mV],[Yd/mV],[Xs/mV],[Ys/mV]),rows:range(1,count(key+"_frequency_hz")+1).map(i=>(reading(key+"_frequency_hz",i),reading(key+"_dut_x_mv",i),reading(key+"_dut_y_mv",i),reading(key+"_standard_x_mv",i),reading(key+"_standard_y_mv",i))))
 } else {
  report-table(header:([频率/Hz],[程序实部/Ω],[程序虚部/Ω]),rows:range(1,count(key+"_frequency_hz")+1).map(i=>(reading(key+"_frequency_hz",i),reading(key+"_real_ohm",i),reading(key+"_imag_ohm",i))))
 }
 report-table(size:8*tpt,header:([频率/Hz],[实部/Ω],[虚部/Ω],[C/nF],[理想容性虚部/Ω],[有符号误差/%]),rows:range(1,count(key+"_frequency_hz")+1).map(i=>(reading(key+"_frequency_hz",i),reading("weak_"+key+"_real",i),reading("weak_"+key+"_imag",i),if is-c{reading("weak_"+key+"_c_nf",i)}else{[—]},if is-c{reading("weak_"+key+"_reference_imag",i)}else{[—]},reading("weak_"+key+"_error_pct",i))))
 plot(((points:frequency-points("weak_"+key+"_real_points"),label:[实部]),(points:frequency-points("weak_"+key+"_imag_points"),label:[虚部],color:red)),x-label:[实际频率/kHz],y-label:[复阻抗分量/Ω])
 if is-c {plot(((points:frequency-points("weak_"+key+"_cap_points"),label:[由容性虚部换算]),),x-label:[实际频率/kHz],y-label:[电容/nF])}
}
#subsection[变容二极管]
#report-table(header:([反偏/V],[实测R/mVrms],[Cx/nF]),rows:range(1,count("varactor_bias_v")+1).map(i=>(reading("varactor_bias_v",i),reading("varactor_r_mv",i),reading("weak_varactor_c_nf",i))))
#plot(((points:points("weak_varactor_points"),label:[实测分压换算]),),x-label:[反偏幅值/V],y-label:[结电容/nF])
#subsection[电阻热噪声统计]
共 #result("weak_noise_total_samples") 个原始X读数全部参与计算，完整原始采样文本在下载源码data.json中，PDF不将均值或直方图替代完整序列。原始采样文件、设置与采样开始时刻请随附件保存。
#report-table(size:8*tpt,header:([端接],[N],[时长/s],[均值/nV],[总体方差/nV²],[总RMS/nV],[谱密度/(nV/√Hz)]),rows:("50","1k","10k","100k").map(k=>(text(k+"Ω"),text(str(count("noise_"+k+"_x_nv"))),result("weak_noise_"+k+"_duration_s"),result("weak_noise_"+k+"_mean_nv"),result("weak_noise_"+k+"_variance_nv2"),result("weak_noise_"+k+"_rms_nv"),result("weak_noise_"+k+"_density"))))
#for k in ("50","1k","10k","100k") {
 subsection([#text(k) Ω原始X分布])
 plot(((points:points("weak_noise_"+k+"_hist_points"),label:[20等宽区间频数],line:false,mark:"square"),),x-label:[原始X区间中心/nV],y-label:[区间样本数])
}
#report-table(size:8*tpt,header:([电阻],[扣本底方差/nV²],[扣除后谱密度/(nV/√Hz)],[理论/(nV/√Hz)],[有符号误差/%]),rows:("1k","10k","100k").map(k=>(text(k+"Ω"),result("weak_noise_"+k+"_subtracted_nv2"),if report.fields.at("weak_noise_"+k+"_resolved")=="1"{result("weak_noise_"+k+"_corrected_density")}else{[差为负，未分辨]},result("weak_noise_"+k+"_theory_density"),if report.fields.at("weak_noise_"+k+"_resolved")=="1"{result("weak_noise_"+k+"_error_pct")}else{[—]})))
#section[讨论与分析]
结合过载、参考相位、频率锁定和稳定等待时间讨论低信噪比下R/θ的可靠性；比较方波奇次项及实际占空比、带宽、衰减误差。阻抗测量应区分引线电阻、实部损耗与容性虚部，检查手动/自动频率和参考状态。变容分压公式假定测量输入阻抗足够高、偏置电阻约2MΩ可忽略其交流影响。热噪声应检查分布、慢漂移和采样相关性；50Ω并非无热噪声标准，未自动反推k，也不把扣除后结果声称完整校准或完整不确定度。1/f噪声及RC滤波拓展须有实际频率扫描，不由单一997Hz数据证明。
#reflection()
#section[实验结论]
据实际强噪声读数、谐波、手动/自动阻抗、变容曲线及热噪声统计填写结论。未记录的波形、动态储备比较、拓展和仪器通讯不得写为已完成。
#records()
