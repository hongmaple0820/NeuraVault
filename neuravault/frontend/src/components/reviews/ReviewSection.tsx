'use client';

import React, { useState, useEffect } from 'react';
import { Card,Avatar, Button, Input, Rate, Tag, message, Space, Typography, Divider } from 'antd';
import { LikeOutlined, LikeFilled, DislikeOutlined, DislikeFilled, FlagOutlined, SendOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import 'dayjs/locale/zh-cn';
import { api } from '@/lib/api';

dayjs.extend(relativeTime);
dayjs.locale('zh-cn');

const { Text, Paragraph } = Typography;
const { TextArea } = Input;

interface User {
  id: number;
  username: string;
  avatar_url?: string;
}

interface Review {
  id: number;
  user_id: number;
  asset_id: number;
  rating: number;
  title: string;
  content: string;
  helpful: number;
  created_at: string;
  user?: User;
  replies?: Review[];
}

interface ReviewStats {
  total_reviews: number;
  average_rating: number;
  rating_distribution: { rating: number; count: number }[];
}

interface ReviewSectionProps {
  assetId: number;
}

export const ReviewSection: React.FC<ReviewSectionProps> = ({ assetId }) => {
  const [reviews, setReviews] = useState<Review[]>([]);
  const [stats, setStats] = useState<ReviewStats | null>(null);
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [rating, setRating] = useState(0);
  const [reviewTitle, setReviewTitle] = useState('');
  const [reviewContent, setReviewContent] = useState('');

  // 加载评论和统计
  const loadReviews = async () => {
    try {
      setLoading(true);
      const [reviewsRes, statsRes] = await Promise.all([
        api.get(`/reviews/assets/${assetId}`),
        api.get(`/reviews/assets/${assetId}/stats`),
      ]);
      
      setReviews(reviewsRes.data?.reviews || []);
      setStats(statsRes.data);
    } catch (error: any) {
      console.error('加载评论失败:', error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (assetId) {
      loadReviews();
    }
  }, [assetId]);

  // 提交评论
  const handleSubmit = async () => {
    if (rating === 0) {
      message.error('请选择评分');
      return;
    }
    if (!reviewTitle.trim()) {
      message.error('请填写评论标题');
      return;
    }
    if (!reviewContent.trim()) {
      message.error('请填写评论内容');
      return;
    }

    try {
      setSubmitting(true);
      await api.post(`/reviews/assets/${assetId}`, {
        rating,
        title: reviewTitle,
        content: reviewContent,
      });
      
      message.success('评论发表成功');
      setRating(0);
      setReviewTitle('');
      setReviewContent('');
      loadReviews();
    } catch (error: any) {
      message.error(error.message || '评论失败');
    } finally {
      setSubmitting(false);
    }
  };

  // 投票评论
  const handleVote = async (reviewId: number, value: number) => {
    try {
      await api.post(`/reviews/${reviewId}/vote`, { value });
      message.success('感谢反馈');
      loadReviews();
    } catch (error: any) {
      message.error(error.message || '投票失败');
    }
  };

  // 举报评论
  const handleReport = async (reviewId: number) => {
    try {
      await api.post(`/reviews/${reviewId}/report`, {
        reason: '内容不当',
      });
      message.success('举报已提交');
    } catch (error: any) {
      message.error(error.message || '举报失败');
    }
  };

  // 计算星级分布
  const renderRatingBar = (stars: number) => {
    if (!stats) return null;
    const total = stats.total_reviews || 1;
    const item = stats.rating_distribution?.find(r => r.rating === stars);
    const count = item?.count || 0;
    const percent = (count / total) * 100;

    return (
      <div style={{ display: 'flex', alignItems: 'center', marginBottom: 4 }}>
        <Text style={{ width: 80 }}>{stars} 星</Text>
        <div style={{ flex: 1, height: 8, backgroundColor: '#f0f0f0', borderRadius: 4, margin: '0 8px' }}>
          <div
            style={{
              width: `${percent}%`,
              height: '100%',
              backgroundColor: '#faad14',
              borderRadius: 4,
            }}
          />
        </div>
        <Text style={{ width: 40, textAlign: 'right' }}>{count}</Text>
      </div>
    );
  };

  return (
    <div style={{ marginTop: 24 }}>
      {/* 评论统计 */}
      {stats && (
        <Card style={{ marginBottom: 24 }}>
          <div style={{ display: 'flex', gap: 32 }}>
            <div style={{ textAlign: 'center' }}>
              <div style={{ fontSize: 48, fontWeight: 'bold', color: '#faad14' }}>
                {stats.average_rating.toFixed(1)}
              </div>
              <Rate disabled defaultValue={Math.round(stats.average_rating)} />
              <div style={{ marginTop: 8 }}>
                <Text type="secondary">{stats.total_reviews} 条评论</Text>
              </div>
            </div>
            
            <Divider type="vertical" style={{ height: 120 }} />
            
            <div style={{ flex: 1 }}>
              {[5, 4, 3, 2, 1].map(stars => (
                <div key={stars}>{renderRatingBar(stars)}</div>
              ))}
            </div>
          </div>
        </Card>
      )}

      {/* 发表评论 */}
      <Card title="发表评论" style={{ marginBottom: 24 }}>
        <Space direction="vertical" style={{ width: '100%' }} size="large">
          <div>
            <Text>评分：</Text>
            <Rate value={rating} onChange={setRating} />
          </div>
          
          <Input
            placeholder="评论标题"
            value={reviewTitle}
            onChange={(e) => setReviewTitle(e.target.value)}
            maxLength={100}
            showCount
          />
          
          <TextArea
            placeholder="分享您的使用体验..."
            value={reviewContent}
            onChange={(e) => setReviewContent(e.target.value)}
            rows={4}
            maxLength={1000}
            showCount
          />
          
          <Button
            type="primary"
            onClick={handleSubmit}
            loading={submitting}
            icon={<SendOutlined />}
            disabled={rating === 0}
          >
            发表评论
          </Button>
        </Space>
      </Card>

      {/* 评论列表 */}
      <div>
        <div style={{ marginBottom: 16, fontSize: 16, fontWeight: 'bold' }}>
          用户评论 ({reviews.length})
        </div>

        {loading ? (
          <div style={{ textAlign: 'center', padding: 32 }}>加载中...</div>
        ) : reviews.length === 0 ? (
          <div style={{ textAlign: 'center', padding: 32, color: '#999' }}>
            暂无评论，快来发表第一条评论吧！
          </div>
        ) : (
          <Space direction="vertical" style={{ width: '100%' }} size="middle">
            {reviews.map((review) => (
              <ReviewItem
                key={review.id}
                review={review}
                onVote={handleVote}
                onReport={handleReport}
              />
            ))}
          </Space>
        )}
      </div>
    </div>
  );
};

// 评论项组件
interface ReviewItemProps {
  review: Review;
  onVote: (reviewId: number, value: number) => void;
  onReport: (reviewId: number) => void;
}

const ReviewItem: React.FC<ReviewItemProps> = ({ review, onVote, onReport }) => {
  const [voteStatus, setVoteStatus] = useState<'up' | 'down' | null>(null);

  const handleVote = (value: number) => {
    const newStatus = value === 1 ? 'up' : 'down';
    setVoteStatus(voteStatus === newStatus ? null : newStatus);
    onVote(review.id, voteStatus === newStatus ? 0 : value);
  };

  return (
    <Card>
      <div style={{ display: 'flex', gap: 16 }}>
        <Avatar
          size={48}
          src={review.user?.avatar_url}
          style={{ backgroundColor: '#1890ff' }}
        >
          {review.user?.username?.[0]?.toUpperCase()}
        </Avatar>
        
        <div style={{ flex: 1 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 8 }}>
            <div>
              <Text strong style={{ marginRight: 8 }}>{review.user?.username}</Text>
              <Rate disabled defaultValue={review.rating} style={{ fontSize: 12 }} />
            </div>
            <Text type="secondary" style={{ fontSize: 12 }}>
              {dayjs(review.created_at).fromNow()}
            </Text>
          </div>
          
          <Paragraph style={{ marginBottom: 12 }}>
            {review.content}
          </Paragraph>
          
          <div style={{ display: 'flex', gap: 16, alignItems: 'center' }}>
            <Button
              type="text"
              size="small"
              icon={voteStatus === 'up' ? <LikeFilled style={{ color: '#52c41a' }} /> : <LikeOutlined />}
              onClick={() => handleVote(1)}
            >
              {review.helpful}
            </Button>
            
            <Button
              type="text"
              size="small"
              icon={voteStatus === 'down' ? <DislikeFilled style={{ color: '#ff4d4f' }} /> : <DislikeOutlined />}
              onClick={() => handleVote(-1)}
            />
            
            <Button
              type="link"
              size="small"
              icon={<FlagOutlined />}
              onClick={() => onReport(review.id)}
              style={{ color: '#999' }}
            >
              举报
            </Button>
          </div>
        </div>
      </div>
    </Card>
  );
};

export default ReviewSection;
