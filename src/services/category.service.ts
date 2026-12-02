import ajax from './ajax';
import { Category } from '@/models/category.model';

interface CategoryResponse {
  status: boolean;
  data: Category[];
}

const STATUS_OK = 200;

export class CategoryService {
  private path: string = '/api/category';

  private categories: Category[] = [];

  public async getList(): Promise<CategoryResponse> {
    if (this.categories.length) {
      return {
        status: true,
        data: this.categories,
      };
    }
    const response = await ajax.get(`${this.path}`);
    const status = response.status === STATUS_OK;
    if (status) {
      this.categories = response.data.data;
    }
    return {
      status,
      data: status ? response.data.data : [],
    };
  }
}
