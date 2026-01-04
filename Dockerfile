FROM elasticsearch:7.6.2

# 从构建上下文复制插件（相对路径）
COPY elasticsearch-analysis-ik-7.6.2.zip /tmp/

# 安装插件
RUN elasticsearch-plugin install -b file:///tmp/elasticsearch-analysis-ik-7.6.2.zip

# 清理
RUN rm /tmp/elasticsearch-analysis-ik-7.6.2.zip