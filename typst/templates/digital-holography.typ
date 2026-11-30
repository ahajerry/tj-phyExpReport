#import "base.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
掌握干涉记录与衍射再现，学习菲涅尔数字全息的采集和重建，比较中值滤波及维纳滤波对再现图质量的影响；测实际光路长度、物/参考光夹角，检查像素采样与再现尺度。
#section[实验原理]
记录强度 $I=abs(O+R)^2=abs(O)^2+abs(R)^2+O R^*+O^*R$，交叉项编码相位信息。CCD/CMOS将干涉图离散采样，数值菲涅尔传播再现物光；零级、共轭像及散斑可能干扰再现，不将强度图直接等同完整复振幅或绝对三维形貌。

各段几何长度相加为总路径长度，实际光程为ΣnL；空气近似n=1时二者近似相同。物光减参考光给带符号差值，其绝对值用于讨论相干长度要求。未测激光线宽/相干长度时，不据“光程差较小”自动宣布满足所有相干条件。

本报告二维几何要求两束在光学平台同高，CCD中心为原点、法向传播为+z、横向像素轴为x。入射前最后两基准点均 $z<0$，向量指向原点，单位向量分别uo、ur，夹角由acos(uo·ur)求。横向载频由方向余弦差$abs(u_(o,x)-u_(r,x))/lambda$决定，条纹周期是波长除该差。不能在非对称入射时无条件用$lambda/(2 sin(theta/2))$，参考光法向入射时才简化为λ/sinθ。离面入射必须改用实际三维测量，不在此二维数据上推断纵向载频。

横向每周期至少两像素是奈奎斯特必要条件，还须考虑像素积分、频谱占据、物光带宽与旁带分离。讲义示意角约30°、要求小于30°，但在其示例λ=632.8nm、像素4.4μm下，若实际横向载频对应大倾角可能混叠；应按实际几何及条纹核对，不能把示意角当实测值或自动改成另一个角。

单次FFT菲涅尔重建采样间隔 $Delta x_("rec")=lambda z/(M Delta x)$、$Delta y_("rec")=lambda z/(N Delta y)$。这是本算法像面采样尺度，不等同装置真实可分辨细节；裁剪M/N必须是实际参与重建的数组尺寸。记录距离与重建距离应按实际设置核对，软件示例0.27–0.65m不自动代替测量。

中值滤波用奇数邻域的中位数替换中心，适于孤立噪点，但可能损失细节；维纳滤波按统计假设估计，讲义要求乘性散斑先同态变换成加性噪声再滤波和反变换。软件“0–100”参数含义须按该程序说明，不能擅称为噪声方差、SNR或窗口尺寸。本报告记录实际处理设置及结果图，图像来自本次实验采集/处理，不使用演示图替代。
#section[实验仪器与步骤]
氦氖激光器、分束镜BS、平面镜M1/M2、两扩束镜、物体、CCD/CMOS与采集计算机、课程菲涅尔/滤波软件。先准直并调同高，两束相交于探测器，再加扩束镜；暗室记录，避免环境振动。禁止直视激光，不用手触摸或口吹光学面。使用实际设备程序保存原始全息图、采用实测距离的菲涅尔再现、中值结果、维纳结果，保留截图中的参数和文件标识。
#section[数据记录与处理]
#for (key,label) in (("object","物光"),("reference","参考光")) {
 subsection(text(label+"路径"))
 report-table(header:([段号],[实际长度/cm],[采用折射率],[段光程/cm]),rows:range(1,count(key+"_segment_cm")+1).map(i=>(text(str(i)),reading(key+"_segment_cm",i),reading(key+"_refractive_index",i),reading("holo_"+key+"_segment_optical_cm",i))))
 [几何总长 #result("holo_"+key+"_length_cm") cm，光程ΣnL=#result("holo_"+key+"_optical_cm") cm。请在附件标出各段起止元件、共同路径和玻璃厚度，不能重复计算反射镜间同一传播段。]
}
物减参考的几何长度差 #result("holo_geometric_difference_cm") cm，带符号光程差 #result("holo_optical_difference_cm") cm，绝对光程差 #result("holo_optical_abs_cm") cm。
#subsection[实际夹角与横向采样]
#report-table(header:([入射光],[末基准点x/cm],[末基准点z/cm]),rows:(([物光],f("object_last_x_cm"),f("object_last_z_cm")),([参考光],f("reference_last_x_cm"),f("reference_last_z_cm"))))
两束实际方向夹角 #result("holo_beam_angle_deg")°。坐标原点及相机法向需现场确认，不把最后基准点到CCD的距离与完整光路总长混用。

激光波长 #f("wavelength_nm") nm，相机实际像素间距 #f("pixel_x_um")×#f("pixel_y_um") μm，裁剪列×行=#f("crop_columns")×#f("crop_rows")；对应记录面视场 #result("holo_sensor_x_fov_mm")×#result("holo_sensor_y_fov_mm") mm。
#if report.fields.at("holo_fringe_period_um",default:"")!="" {[几何预测横向条纹周期 #result("holo_fringe_period_um") μm，即 #result("holo_fringe_period_pixels") 像素/周期。]}
采样诊断：#result("holo_sampling_state")。
#if count("fringe_span_pixels")>0 {
 report-table(header:([实际跨距/像素],[完整周期数],[周期/像素],[周期/μm]),rows:range(1,count("fringe_span_pixels")+1).map(i=>(reading("fringe_span_pixels",i),reading("fringe_period_count",i),reading("holo_measured_period_pixels",i),reading("holo_measured_period_um",i))))
 [请沿实际横向、同一物区量相邻同类条纹，跨n周期需n+1条相位相同的条纹。不在未分离局部物相位时把条纹周期反推为唯一的光束夹角。]
} else {[未输入条纹跨距核对；请保留原始局部条纹放大图。]}
#subsection[再现距离、尺度与处理设置]
实际记录距离 #f("recording_distance_m") m，软件采用再现距离 #f("reconstruction_distance_m") m，两者差 #result("holo_distance_difference_m") m。
#report-table(header:([像面采样步长x/μm],[像面采样步长y/μm],[像面视场x/mm],[像面视场y/mm]),rows:((result("holo_reconstruction_x_um"),result("holo_reconstruction_y_um"),result("holo_reconstruction_x_fov_mm"),result("holo_reconstruction_y_fov_mm")),))
实际中值窗口参数 #f("median_window")（0表示未做，正值为奇数边长）；实际维纳软件原始参数 #f("wiener_setting")，其具体含义及是否使用同态处理应在原始截图中说明。比较时须同一裁剪、显示范围和归一化，不能把显示拉伸造成的“更清晰”当作无偏定量改进。
#section[本次真实图像记录]
按上传顺序：1原始记录全息图、2菲涅尔再现、3中值结果、4维纳结果；之后为原始签字记录等。若顺序不同请在图内明确标识。缺图时只标未提供，不能将实验讲义演示图或生成图当本次结果。
#let stages=([原始全息记录],[菲涅尔算法再现],[中值滤波后再现],[维纳滤波后再现])
#for i in range(4) {
 subsection(stages.at(i))
 if i < report.images.len() {
  block(breakable:false)[#image(report.images.at(i),width:100%,height:13cm,fit:"contain")]
 } else {[未提供本阶段实际图像，请补入对应采集/处理文件。]}
}
#section[分析与讨论]
结合光程差、物/参考光强比例、偏振和夹角说明干涉可见度及频谱分离；检查像素采样、混叠、零级和共轭像。比较原再现、中值和维纳的散斑抑制、边缘模糊与细节保留，说明同态变换及统计假设。未提供无噪真值时不自动给PSNR或“真实误差”，也不把像面采样间隔等同光学分辨率或精确三维测量能力。
#reflection()
#section[实验结论]
按实际光路、夹角、采样与四阶段图像填写结论，缺图或未执行滤波时注明未完成。请保存原图、处理参数和裁剪/显示条件，不能仅提交处理后的漂亮图而丢失原始记录。
#let records() = {
if report.tables.len()>0 {
 pagebreak()
 section[附加原始数据表]
 for t in report.tables {subsection(text(t.title));report-table(header:t.headers.map(record-text),rows:t.rows.map(row=>row.map(record-text)),size:8pt,breakable:true)}
}
if report.images.len()>4 {
 pagebreak()
 section[附加原始记录]
 for name in report.images.slice(4) {block(breakable:false)[#image(name,width:100%,height:19cm,fit:"contain")];pagebreak(weak:true)}
}
}
#records()
