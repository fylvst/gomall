# 处理流程
## 用户query预处理
使用调试好的prompt，调用LLM从用户输入抽取结构化信息
## 商品召回
### 标签召回
高精度匹配用户明确功能词（如“护龈”）时非常命中的召回。
- 在商品表建立 inverted index（Elasticsearch、OpenSearch、或基于 PostgreSQL 的 GIN on jsonb）。
- 当用户 query 被解析为 core_need = 护龈，直接在 tags 上做布尔查询或带权匹配。
### 规则召回
当用户指定品类、预算、品牌时，快速过滤一大类候选（高召回）。
- 基于 category / brand / price range / rating threshold 的 DB 查询或搜索引擎过滤。
### 向量召回
解决 query 的语义匹配（用户可能写“牙龈出血怎么办”而不是“护龈”），捕获模糊/长尾需求。
- 重新实现indexer接口，实现多个字段分别嵌入与存储，对商品title，desc，review分别做embedding
- 使用前文合成的 embedding_text，对用户 query 做 embedding（或对 query 做检索提示 embedding）。
- 在向量 DB（Milvus/FAISS/pgvector/Weaviate）上做 ANN 查询，得到 top-N（通常 100-500）候选及相似度分数（cosine 或 inner product）。(进阶：tittle，desc，review分别做embedding分别匹配再融合)
### 合并候选集
把三路候选并到一起成一个候选 map（id -> CandidateInfo）。常见做法：
- 合并：union(tagCandidates, catCandidates, vecCandidates)
- 去重：用 map keyed by product id
- 保存每路的原始分数（tag_score, cat_score, vec_score），未命中的路赋 0
- 可追踪来源（source bitmask），方便解释“为什么被推荐”（来自 tag/vec/
- cat）