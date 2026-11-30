#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
搭建基本桥结构，比较杆件受拉受压及载荷分配；用PASCO平台测复杂桥自由振动与受迫响应，结合FFT、实际振型和节点观察识别模态，研究激励、附加质量及质量位置对频率的影响。
#section[实验原理]
静力称重传感器测杆件轴向力，方向由实际标定和接线决定，不能只凭正数机械判为受拉。三次读数给均值和均值重复性标准不确定度 $u_A=sqrt(sum(F_i-bar(F))^2/(3 times 2))$；原始符号保留，按用户标定的受拉方向判均值拉压。均值近零时还须结合误差和仪器零漂判断，不能把符号微小变化当明确力学转变。

复杂桥自由振动可有多个固有频率和振型。Capstone频谱提供峰位，最强峰不一定基频，不同传感器观察到的峰也不一定属于同一模态。每个实际工况和人工匹配模态记录六通道、各三次独立敲击的峰频，给通道均值和重复性分量；六通道均值仅作一致性诊断，不把六通道当六个独立重复样本或给虚假的缩小误差。传感器均值极差提示峰选择或局部响应差异。

采样率fs决定奈奎斯特频率fs/2，正模态频率须严格低于该界限；FFT原始谱可包含直流和奈奎斯特端点。频率分辨率取决于真实采样时长、窗和处理，不能把图上每格1Hz当仪器频率分辨率。软件接收Capstone已导出的实际FFT，不重新构造缺失时间序列或按示例峰生成频谱。

受迫振动用实际电压幅值、频率和六通道力响应记录，归一化是本频率组最大力幅值的比例，仅用于比较力响应分布，不是位移振型，也没有相位信息。节点与腹点由现场振动观察记录；未记录相位/位移时，不能从力幅值单独恢复模态形状。质量/刚度/边界变化均影响频率，未给完整结构和有限元模型时不反演桥梁刚度或损伤位置。
#section[实验仪器与操作]
PASCO 850接口、Capstone、称重传感放大器、基本/复杂桥杆件、砝码和SF-9324机械驱动器。基本桥的测量杆用两个较短杆加传感器替换，保持等长，按实际示意图标杆号；无外加砝码时调零，讲义挂载1.5kg（三个0.5kg含称钩），三次记录。建议比较三角、垂直沃伦、完整沃伦与普拉特，其余结构可按实际搭建补充，不自动假定均已完成。

复杂拱桥五个5N传感器及一个100N驱动力传感器按实际位置连接，本报告编号1–5为5N、6为100N；映射图随附件保留。实际采样率 #f("sample_rate_hz") Hz，讲义70Hz/显示0–35Hz；敲击横梁中部三次，逐通道用FFT工具读实际峰。受迫按实测频率逐个驱动，讲义源幅度3V、约5s，观察节点并尝试更低频以排查未激发的基频。改变对称/反对称激励、质量和悬挂位置，工况编号分别记录；移除杆件等拓展须有实际前后数据，不自动推断损伤。
#section[数据记录与处理]
#subsection[基本结构静力]
结构码1矩形、2三角、3小沃伦、4垂直沃伦、5完整沃伦、6普拉特。实际受拉符号 #f("tension_sign")（1为正，−1为负）。杆件、支座、挂载点坐标和桥长/几何随原始照片标注，本报告不从结构名猜测杆长或理论内力。
#report-table(size:7.5*tpt,inset:2*tpt,header:([结构],[杆号],[总挂载/kg],[量程/N],[第1次/N],[第2次/N],[第3次/N],[均值/N],[uA/N],[均值方向]),rows:range(1,count("static_structure")+1).map(i=>(reading("static_structure",i),reading("static_member",i),reading("static_mass_kg",i),reading("static_range_n",i),reading("static_force_1_n",i),reading("static_force_2_n",i),reading("static_force_3_n",i),reading("bridge_static_mean_n",i),reading("bridge_static_u_n",i),reading("bridge_static_state",i))))
请比较同载荷位置及同杆件作用下的结构差异，不将所有杆力简单相加当作外载荷，平衡还涉及方向、支反力和几何。
#subsection[自由振动：工况与三次峰位]
激励编码1对称、2反对称、3其他。附加质量0时位置填0；有附加质量时须在实际坐标图说明原点和分布，单位置列代表本次单个等效挂载位置，多个分散砝码需另附分布图，不合并假称一点。
#report-table(size:7.5*tpt,inset:2*tpt,header:([工况],[模态],[通道],[激励],[附加/kg],[位置/mm],[峰1/Hz],[峰2/Hz],[峰3/Hz],[均值/Hz],[uA/Hz]),rows:range(1,count("free_condition")+1).map(i=>(reading("free_condition",i),reading("free_mode",i),reading("free_sensor",i),reading("free_excitation",i),reading("free_mass_kg",i),reading("free_position_mm",i),reading("free_frequency_1_hz",i),reading("free_frequency_2_hz",i),reading("free_frequency_3_hz",i),reading("bridge_free_mean_hz",i),reading("bridge_free_u_hz",i))))
基准工况 #f("reference_condition")。下表均值是六通道平均频率，极差是六通道均值最大减最小；仅同模态编号且激励相同才显示对基准变化，模态匹配仍需现场振型依据。更改结构或质量后发生模态交叉时不能仅按频率排序视为同一模态。
#report-table(size:8*tpt,header:([工况],[模态],[激励],[附加/kg],[位置/mm],[六通道均值/Hz],[通道极差/Hz],[对基准变化/%]),rows:range(1,int(report.fields.at("bridge_mode_count"))+1).map(i=>(reading("bridge_mode_condition",i),reading("bridge_mode_id",i),reading("bridge_mode_excitation",i),reading("bridge_mode_mass_kg",i),reading("bridge_mode_position_mm",i),reading("bridge_mode_frequency_hz",i),reading("bridge_mode_spread_hz",i),if report.fields.at(ix("bridge_mode_change_pct",i),default:"")==""{[未匹配]}else{reading("bridge_mode_change_pct",i)})))
#subsection[受迫响应与节点观察]
#report-table(size:8*tpt,header:([工况],[模态],[通道],[实际驱动/Hz],[源幅值/V],[力幅值/N],[本组六通道最大值归一化]),rows:range(1,count("forced_condition")+1).map(i=>(reading("forced_condition",i),reading("forced_mode",i),reading("forced_sensor",i),reading("forced_frequency_hz",i),reading("forced_drive_v",i),reading("forced_response_n",i),reading("bridge_forced_relative",i))))
同频组全为0时归一化记0并表示无可分辨力幅值，不能据此称所有位置是位移节点。3V的有效值/峰值定义应与实际软件一致，源电压不能换算为未知的机械驱动力。
#if count("node_condition")==0 {[未输入节点坐标；请用实际照片、振型视频和文字观察记录，不自动画节点。]} else {
 report-table(header:([工况],[模态],[实际x/mm],[实际y/mm],[1节点2腹点]),rows:range(1,count("node_condition")+1).map(i=>(reading("node_condition",i),reading("node_mode",i),reading("node_x_mm",i),reading("node_y_mm",i),reading("node_kind",i))))
}
#subsection[Capstone原始FFT谱]
#if count("fft_scan")==0 {[未输入数值FFT谱；峰位表必须有对应实际Capstone谱图/原始文件附件，本报告不生成示例频谱。]} else {
 let seen=()
 for i in range(1,count("fft_scan")+1) {
  let id=str(int(float(report.fields.at(ix("fft_scan",i)))))
  if not seen.contains(id) {
   seen.push(id)
   [FFT谱 #text(id)，工况 #reading("fft_condition",i)、通道 #reading("fft_sensor",i)。]
   plot(((points:points("bridge_fft_"+id+"_points"),label:[实际Capstone导出]),),x-label:[频率/Hz],y-label:[原始FFT幅值（单位见附件）])
  }
 }
}
#section[讨论与分析]
解释基本桥拉压杆件和三角/竖向支撑作用，比较完整沃伦与普拉特的载荷路径。结合实际谱峰、六通道一致性、自由/受迫观察确认基频和高阶模态，讨论激励对称性及测点恰在节点时可能漏掉模态。比较质量总量与位置、支座/连接和移除杆件的影响，未测拓展注明未测；频移不是对真实桥梁工程安全的自动判定。
#reflection()
#section[实验结论]
按实际静力均值、三次峰频、模态匹配、受迫响应及节点附件填写，未给位移/相位时不声称已恢复完整振型。回归重复性不包括传感器标定、FFT窗及峰识别的完整不确定度。
#records()
