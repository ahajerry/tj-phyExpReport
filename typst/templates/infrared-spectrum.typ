#import "base.typ": *
#import "charts.typ": *
#let reading(key,i)=text(report.fields.at(ix(key,i),default:"").clusters().join("\u{200b}"))
#let result(key)=text(report.fields.at(key,default:""))
#show: report-layout
#cover()
#section[实验目的]
熟悉傅里叶红外光谱仪、背景测量与KBr压片，结合实测吸收峰和实际谱库对未知样品作定性比较；用薄膜透射干涉求薄/厚聚丙烯及聚乙烯的区间等效折射率。
#section[实验原理]
红外光谱反映分子振动/转动及化学环境，吸收峰的位置、形状与强度共同构成鉴定证据。FTIR通过干涉仪编码并傅里叶重建光谱，测样前采背景；透过率百分数T与吸光度$A=-log_10(T/100)$。本报告保留模式和原始值，T≤0时不替换成任意小正数，吸光度为未确定；相对T>100%或负A也不截断，需检查背景与漂移。未经厚度/浓度及标定不能凭峰高直接推算含量。

定性表只比较人工识别的峰和所选参考位置，记录波数差与波长λ(μm)=10000/σ($"cm"^(-1)$)；需要结合整谱、指纹区、谱库候选及化学背景，不能由单峰差最小自动确认化合物。软件匹配分数应由本次真实检索输出，网页不编造谱库排名或鉴定置信度。

正入射薄膜相邻同类透射极大满足$2n d=m lambda$。跨x个完整同类干涉间隔，课程近似式$n_("eff")=x/[2d(sigma_2-sigma_1)]$，σ单位$"cm"^(-1)$、d须从μm乘$10^(-4)$成cm。x是两端之间完整间隔数，中间极大个数为x−1，不能把混合的极大/极小算同类。讲义原图PP示例厚度7.8/13.6μm，本次均取实际确认值，PE须填真实厚度。

该区间公式假定折射率变化足够慢；色散下更接近$n+sigma dif n/dif sigma$的区间平均，不是无条件单点相折射率。报告将结果放在区间中点σ处作比较，不从一对极值恢复完整色散或阶数。吸收带、厚度不均和多重反射相位也会影响条纹定位。
#section[实验仪器与操作]
NICOLET IR380/IR200、EZOMNIC、压片机、玛瑙研钵、干燥灯、KBr及实际样品。按仪器状态和教师流程预热，控制水分/CO2，先背景再样品，保持样品方向与光路；保存SPA和CSV。本次扫描 #f("scan_count") 次、实际分辨率 #f("resolution_cm") $"cm"^(-1)$，讲义示例32次/4$"cm"^(-1)$，不自动代替本次设置。

采用压片时，KBr预先按讲义干燥并避免吸潮，研细、均匀混合；本次样品质量 #f("sample_mass_mg") mg、KBr #f("kbr_mass_mg") mg（非压片法填0并在附件说明）。压片加压/卸压和模具装配按现场设备额定流程执行，取片用镊子，透明无裂痕/局部发白，不用手拿；保留实际压力表单位及操作记录。潮湿可带来约3450和1640$"cm"^(-1)$水吸收，不能据此单独认定未知有羟基或特定官能团。
#section[数据记录与处理]
原谱代码1未知样品、2薄PP、3厚PP、4PE。全部原始点及输入顺序保留在可编辑源码data.json；下图采用从低到高的通常数值横轴，可能与仪器习惯的反向波数显示不同，不改变实际谱峰或原始数组。
#let samples=(("01","未知定性样品"),("02","薄聚丙烯"),("03","厚聚丙烯"),("04","聚乙烯"))
#for (id,label) in samples {
 subsection(text(label+"实际谱"))
 [实际 #result("ftir_sample_"+id+"_count") 点，波数 #result("ftir_sample_"+id+"_min_cm") 至 #result("ftir_sample_"+id+"_max_cm") $"cm"^(-1)$，输入模式 #result("ftir_sample_"+id+"_mode")（1为T%、2为A）。非正T导致未确定吸光度的点数 #result("ftir_sample_"+id+"_unresolved")。]
 plot(((points:points("ftir_trans_"+id+"_points"),label:[实际T或由实际A换算]),),x-label:[波数σ/$"cm"^(-1)$],y-label:[T/%])
 if report.plots.keys().contains("ftir_abs_"+id+"_points") {plot(((points:points("ftir_abs_"+id+"_points"),label:[实际A或由正T换算],line:false),),x-label:[波数σ/$"cm"^(-1)$],y-label:[吸光度A])} else {[本谱全部T非正，吸光度未确定，需重测。]}
}
#subsection[未知样品定性峰与人工参考比较]
#report-table(header:([实际峰σ/$"cm"^(-1)$],[人工参考σ/$"cm"^(-1)$],[实际减参考/$"cm"^(-1)$],[对应波长/μm]),rows:range(1,count("peak_wavenumber_cm")+1).map(i=>(reading("peak_wavenumber_cm",i),reading("peak_reference_cm",i),reading("ftir_peak_difference_cm",i),reading("ftir_peak_wavelength_um",i))))
请在原始表/截图标明各峰归属、强弱/形状、参考来源、实际谱库候选及软件匹配分数。上表不给自动核定物质名称；水、CO2、基线及制样引入的谱线须与未知结构证据区分。
#subsection[三薄膜同类极大与区间折射率]
实际厚度：薄PP #f("pp_thin_um") μm，厚PP #f("pp_thick_um") μm，PE #f("pe_thickness_um") μm。必须确认两端是同类干涉极大，而不是材料吸收极小。
#report-table(header:([薄膜代码],[低σ/$"cm"^(-1)$],[高σ/$"cm"^(-1)$],[完整间隔x],[中点σ/$"cm"^(-1)$],[区间等效n]),rows:range(1,count("fringe_sample")+1).map(i=>(reading("fringe_sample",i),reading("fringe_low_cm",i),reading("fringe_high_cm",i),reading("fringe_order_intervals",i),reading("ftir_midpoint_cm",i),reading("ftir_effective_index",i))))
#for (id,label) in samples.slice(1) {subsection(text(label+"区间结果"));plot(((points:points("ftir_index_"+id+"_points"),label:[实际同类极大区间],line:false),),x-label:[区间中点波数/$"cm"^(-1)$],y-label:[等效折射率])}
#section[分析与讨论]
结合整谱及真实谱库讨论未知样品候选，说明干燥、背景、分辨率及制样影响；比较两厚度PP和PE区间结果，分析色散、吸收带、条纹阶数、膜厚和非正透过率。未测独立膜厚/阶数时不能用预设折射率反向造实测条纹；未自动完成膜厚与极值定位的不确定度预算。
#reflection()
#section[实验结论]
记录本次实际鉴定证据与三种膜的区间结果，区分候选鉴定和确认结果、区间等效量与单点相折射率；附原谱、制样和参数。
#records()
