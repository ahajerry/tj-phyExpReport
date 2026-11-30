#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
认识台式核磁共振射频、梯度、谱仪和磁体部件，检测不同偏共振FID；使用实际CPMG/IR采集估计T2/T1并理解两者区别；完成真实磁共振成像，记录序列和采样尺度。
#section[实验原理]
自旋核在静磁场中产生纵向净磁化，射频共振激励使其偏离平衡。$f_0=(gamma/(2pi))B_0$，本次采用γ/(2π)=#f("proton_gamma_mhz_t") MHz/T，不能把角频率旋磁比直接代入频率公式。90°脉冲后产生横向磁化，接收线圈得到FID；失相包含磁场不均匀造成的$T_2^*$，与自旋回波消除静态失相后测得的T2区分。

软件SF单位MHz、O1单位Hz，实际射频中心fRF=SF+O1×$10^(-6)$ MHz。接收基带FID振荡表现为相对接收频率的偏移，不能把屏幕振荡直接当约21MHz的全部拉莫尔频率；频差正负还依解调约定。本报告四状态相对频差以人工辨识的共振记录为基准，只作设置差。共振记录中心频率用于近似场强，不从“曲线不振荡”给出零误差的绝对频率。

CPMG重复回波包络采用$S(t)=A exp(-t/T_2)+C$；IR保留相位的信号采用$S(t)=A(1-eta exp(-t/T_1))+C$，幅值模式采用$S(t)=A abs(1-eta exp(-t/T_1))+C$。η为本次采用反转系数，理想180°为2；不完善反转、幅值噪声底和多组分样品会带来模型偏差，不能把幅值数据直接拟合成带符号恢复或随意给负号。每种实际时间至少5点，保留基线，不取对数删除零/负点；CPMG输入真实回波时刻，而非回波间隔或序号。

拟合使用float64有界对数时间搜索240格及黄金分割细化；每个时间候选用线性最小二乘同时求A/C，要求A>0，拒绝平坦、无有效解及边界最优。给时间、幅度、基线与R²，不自动给可信区间或多组分结论。成像利用选层、频率/相位编码填充k空间并重建，FOV除矩阵得到采样像素尺寸，不等同真实空间分辨率；未在此网页伪造或替代仪器重建图像。
#section[实验仪器与操作]
课程EDUMR台式核磁成像仪、油等实际样品与TeachNM软件。记录本次样品、温度及匀场设置，按实验室流程操作射频/梯度/磁体柜。硬脉冲FID序列先以SF约21MHz、O1约0Hz查找，再按实际信号调O1；讲义采用30000Hz步进后逐级细调，所有最终设置取实际记录。项目2–4操作在讲义中转引实验室手册，本报告不补造厂家默认脉冲/梯度表；实际CPMG、IR和成像序列图、回波选择、TR/TE/TI及仪器输出必须附后。
#section[数据记录与处理]
#subsection[四类FID与采样设置]
状态代码1原始振荡、2偏共振、3接近共振、4共振，分类为本次实际观察，不由频率大小自动判定。
#report-table(header:([状态代码],[SF/MHz],[O1/Hz],[合成fRF/MHz],[相对状态4/Hz]),rows:range(1,count("fid_state")+1).map(i=>(reading("fid_state",i),reading("fid_sf_mhz",i),reading("fid_o1_hz",i),reading("nmr_rf_mhz",i),reading("nmr_relative_offset_hz",i))))
人工共振记录fRF=#result("nmr_resonance_mhz") MHz，对应近似B0=#result("nmr_field_t") T；确认本次采用的旋磁比定义和单位。

实际90°硬脉冲宽 #f("fid_p90_us") μs，重复时间 #f("fid_tr_ms") ms，采样率 #f("fid_sample_khz") kHz、TD=#f("fid_points")、NS=#f("fid_averages")。按采样率定义算相邻点间隔 #result("nmr_sample_interval_us") μs，首末点跨时 #result("nmr_acquisition_ms") ms，DFT频点间隔 #result("nmr_bin_hz") Hz；若本机SW定义为半带宽等须先换算实际采样率，不能自动乘2猜测。
#for (key,label,xkey,ykey) in (("t2","CPMG横向弛豫","t2_echo_ms","t2_amplitude"),("t1","IR纵向恢复","t1_delay_ms","t1_signal")) {
 subsection(text(label))
 report-table(header:([实际时刻/ms],[实际信号（单位见原始记录）]),rows:range(1,count(xkey)+1).map(i=>(reading(xkey,i),reading(ykey,i))))
 plot(((points:points("nmr_"+key+"_points"),label:[实测],line:false),(points:points("nmr_"+key+"_curve"),label:[含基线模型],marks:false,color:red)),x-label:[实际回波时间或TI/ms],y-label:[原始信号单位])
 [本次搜索下/上限 #f("relax_min_ms") / #f("relax_max_ms") ms；拟合时间 #result("nmr_"+key+"_ms") ms，A=#result("nmr_"+key+"_amplitude")，C=#result("nmr_"+key+"_baseline")，R²=#result("nmr_"+key+"_r2")。统计相关、温度、反转效率、回波选择和多组分模型误差未自动完成不确定度预算。]
}
IR实际模式 #f("ir_mode")（1相位保留符号、2幅值），采用η=#f("ir_inversion_factor")。幅值模型的拐点不能靠平滑删除；需根据本次序列和解调确认模型适用性。
#subsection[本次成像设置与实际图像]
#report-table(header:([TR/ms],[TE/ms],[FOVx/mm],[FOVy/mm],[矩阵列×行],[层厚/mm]),rows:((f("image_tr_ms"),f("image_te_ms"),f("image_fov_x_mm"),f("image_fov_y_mm"),[#f("image_columns")×#f("image_rows")],f("image_slice_mm")),))
采样像素x=#result("nmr_image_x_pixel_mm") mm、y=#result("nmr_image_y_pixel_mm") mm。实际成像序列、层位/方向、k空间和重建图请在附件标注；不同TR/TE的图像应保持显示条件进行比较，不从单张图像自动判断临床病理或器件真实分辨率。
#section[分析与讨论]
解释有限激励带宽内都可见信号、偏共振与解调频差、FID衰减与T2的差别。比较CPMG/IR模型、采样间隔与拟合范围影响；分析没有信号时样品、射频、匀场、脉冲和接收设置的可能原因。依据本次实际图像解释选层和空间编码，不将FOV/矩阵的像素尺寸直接当已测最小可分辨结构。
#reflection()
#section[实验结论]
按实际FID、CPMG、IR和仪器成像给出频率、近似场强和弛豫参数及适用范围，缺少原始波形、序列手册或图像时如实注明限制。
#records()
